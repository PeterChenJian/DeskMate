"""Build both packages from the project root. See packaging/README.md."""
from datetime import datetime
import hashlib
import json
import os
from pathlib import Path
import plistlib
import shutil
import struct
import subprocess
import sys
import tempfile

root = Path(__file__).resolve().parents[1]
dist = root / 'dist'
mac = root / 'packaging/macos'
version = (root/'VERSION').read_text().strip()
stamp = os.getenv('DESKMATE_UPDATED') or datetime.now().astimezone().isoformat(timespec='seconds')
dist.mkdir(exist_ok=True)


def run(*args, **kw):
    subprocess.run(args, check=True, **kw)


def linux(tmp):
    stage = tmp/'deb'
    control = stage/'DEBIAN'
    docs = stage/'usr/share/doc/deskmate'
    apps = stage/'usr/share/applications'
    icons = stage/'usr/share/icons/hicolor/scalable/apps'
    binary = stage/'usr/bin/deskmate'
    for d in (control,docs,apps,icons,binary.parent):
        d.mkdir(parents=True)
    env = dict(os.environ, GOARCH='amd64', GOOS='linux', CGO_ENABLED='0')
    run('go','build','-buildvcs=false','-trimpath','-ldflags',f'-s -w -X main.updated={stamp}',
        '-o',binary,'.',cwd=root,env=env)
    desktop = (root/'local.DeskMate.desktop').read_text().splitlines()
    (apps/'local.DeskMate.desktop').write_text(''.join(
        ('Exec=/usr/bin/deskmate' if line.startswith('Exec=') else line)+'\n' for line in desktop))
    shutil.copyfile(root/'deskmate.svg',icons/'local.DeskMate.svg')
    shutil.copyfile(root/'assets/README.md',docs/'assets.md')
    (docs/'version.txt').write_text(f'DeskMate {version}\n{stamp}\n')
    files = sorted(p for p in (stage/'usr').rglob('*') if p.is_file())
    size = sum((p.stat().st_size+1023)//1024 for p in files)
    (control/'control').write_text(f"""Package: deskmate
Version: {version}
Architecture: amd64
Section: utils
Priority: optional
Maintainer: DeskMate <deskmate@localhost>
Installed-Size: {size}
Depends: python3 (>= 3.9), python3-gi, python3-cairo, python3-pil, gir1.2-gtk-4.0 (>= 4.12), tzdata, ca-certificates
Recommends: systemd, pkexec, ddcutil
Description: DeskMate desktop companion
 Flip clock, live weather, interactive aquarium and dual-display controls.
""")
    (control/'md5sums').write_text(''.join(
        f'{hashlib.md5(p.read_bytes()).hexdigest()}  {p.relative_to(stage)}\n' for p in files))
    run('dpkg-deb','--root-owner-group','-Zxz','--build',stage,dist/f'deskmate_{version}_amd64.deb')


def universal(slices, out):
    # FAT_MAGIC header with two 16 KiB aligned Mach-O slices.
    data = bytearray(struct.pack('>II',0xcafebabe,2)+bytes(40))
    for n,p in enumerate(slices):
        raw = p.read_bytes()
        magic,cpu,sub = struct.unpack_from('<III',raw)
        assert magic == 0xfeedfacf and cpu == (0x1000007,0x100000c)[n]
        data.extend(bytes(-len(data) % 16384))
        struct.pack_into('>IIIII',data,8+20*n,cpu,sub,len(data),len(raw),14)
        data.extend(raw)
    out.write_bytes(data)
    out.chmod(0o755)


def icon(tmp, dest):
    from PIL import Image
    if sys.platform == 'darwin':
        run('rsvg-convert','-w','1024','-h','1024','-o',tmp/'icon.png',root/'deskmate.svg')
    else:
        import gi
        gi.require_version('Gdk','4.0')
        from gi.repository import Gdk,GLib
        svg=(root/'deskmate.svg').read_text().replace('width="128" height="128"','width="1024" height="1024"')
        Gdk.Texture.new_from_bytes(GLib.Bytes.new(svg.encode())).save_to_png(str(tmp/'icon.png'))
    Image.open(tmp/'icon.png').save(dest, format='ICNS')


def darwin(tmp):
    folder=tmp/'image'
    app=folder/'DeskMate.app'
    contents=app/'Contents'
    resources=contents/'Resources'
    exe=contents/'MacOS/DeskMate'
    for d in (resources,exe.parent):
        d.mkdir(parents=True)
    slices=[]
    for arch in ('amd64','arm64'):
        env=dict(os.environ, GOOS='darwin', GOARCH=arch, CGO_ENABLED='0')
        slices.append(tmp/arch)
        run('go','build','-buildvcs=false','-trimpath','-ldflags','-s -w','-o',slices[-1],'.',cwd=mac,env=env)
    universal(slices,exe)
    info = dict(CFBundleName='DeskMate', CFBundleDisplayName='DeskMate', CFBundleLocalizations=list(json.loads((root/'languages.json').read_text())),CFBundleExecutable='DeskMate',
                CFBundleIdentifier='local.DeskMate',CFBundlePackageType='APPL',CFBundleIconFile='DeskMate.icns',
                CFBundleVersion=version,CFBundleShortVersionString=version,CFBundleInfoDictionaryVersion='6.0',
                LSMinimumSystemVersion='13.0',NSHighResolutionCapable=True,DeskMateUpdated=stamp)
    (contents/'Info.plist').write_bytes(plistlib.dumps(info))
    (contents/'PkgInfo').write_bytes(b'APPL????')
    icon(tmp,resources/'DeskMate.icns')
    shutil.copytree(root/'assets',resources/'assets')
    (resources/'index.html').write_text((mac/'index.html').read_text()
        .replace('@VERSION@',version).replace('@UPDATED@',stamp.replace('T',' ')))
    (resources/'languages.js').write_text('window.languages = ' + (root/'languages.json').read_text() + ';')
    shutil.copyfile(mac/'app.js', resources/'app.js')
    mod=subprocess.check_output(['go','list','-m','-f','{{.Dir}}','github.com/ebitengine/purego'],cwd=mac,text=True).strip()
    shutil.copyfile(Path(mod)/'LICENSE',resources/'purego-LICENSE.txt')
    dmg=dist/f'DeskMate-{version}-universal.dmg'
    if sys.platform=='darwin':
        run('codesign','--force','--sign','-',app)
        (folder/'Applications').symlink_to('/Applications')
        run('hdiutil','create','-ov','-format','UDZO','-volname','DeskMate','-srcfolder',folder,dmg)
    else:
        image=tmp/'desk.hfs'
        with image.open('wb') as f: f.truncate(48*1024*1024)
        run('mkfs.hfsplus','-v','DeskMate',image)
        run('hfsplus',image,'addall',folder)
        run('hfsplus',image,'chmod','755','/DeskMate.app/Contents/MacOS/DeskMate')
        run('hfsplus',image,'symlink','/Applications','/Applications')
        run('fsck.hfsplus','-fn',image)
        run('dmg','build',image,dmg,stdout=subprocess.DEVNULL)


if __name__=='__main__':
    targets=sys.argv[1:] or ['deb','dmg']
    with tempfile.TemporaryDirectory() as work:
        for target in targets:
            {'deb':linux,'dmg':darwin}[target](Path(work))
    (dist/'SHA256SUMS').write_text(''.join(
        f'{hashlib.sha256(p.read_bytes()).hexdigest()}  {p.name}\n'
        for p in sorted(dist.iterdir()) if p.suffix in ('.deb','.dmg')))
    print('DeskMate',version,stamp)
