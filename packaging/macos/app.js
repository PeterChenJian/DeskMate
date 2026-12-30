'use strict';
const $=q=>document.querySelector(q);
const prefs={
  get(key,fallback){try{return localStorage.getItem(key)||fallback}catch{return fallback}},
  set(key,v){try{localStorage.setItem(key,v)}catch{}}
};
function systemLanguage(){
  for(const tag of navigator.languages){
    const base=tag.split('-')[0];
    if(base==='zh')return /-(TW|HK|MO|Hant)/i.test(tag)?'zh-TW':'zh-CN';
    if(base==='pt')return 'pt-BR';
    if(Object.hasOwn(languages,base))return base;
  }
  return 'en';
}
const preference=prefs.get('language','auto');
const locale=Object.hasOwn(languages,preference)?preference:systemLanguage();
const t=languages[locale];
document.documentElement.lang=locale;
document.title=$('strong').textContent=t.app;
for(const button of document.querySelectorAll('nav button'))button.textContent=t[button.dataset.page];
$('#settings').textContent=t.displays;
$('#updated').textContent=t.updated;
$('#language').textContent=locale==='en'?t.language:t.language+' / Language';
$('#locale').add(new Option(t.auto,'auto'));
for(const [id,dictionary] of Object.entries(languages))$('#locale').add(new Option(dictionary.native,id));
$('#locale').value=preference;
$('#locale').onchange=e=>{prefs.set('language',e.target.value);location.reload()};
$('#city').setAttribute('aria-label',t.city);
$('form button').textContent=t.search;
$('#feed').textContent='＋ '+t.feed;
$('#tank canvas').title=t.feedHint;
const post=s=>window.webkit?.messageHandlers.desk.postMessage(s);
const cards=[t.main,t.pad].map((name,i)=>{
  const card=document.createElement('div');
  card.className='card';
  card.innerHTML='<div class="row"><svg class="monitor" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6"><rect x="2" y="3" width="20" height="14" rx="2"/><path d="M12 17v4M7 21h10"/></svg><b>'+name+'</b><select hidden></select><output>' + t.detecting + '</output></div><div class="row">☼<input disabled type="range" min="1" max="100" aria-label="'+name+' '+t.brightness+'">☀</div>';
  $('aside').append(card);
  const input=card.querySelector('input'),out=card.querySelector('output'),select=card.querySelector('select');
  select.onchange=()=>post('status');
  let delay;
  input.oninput=()=>{
    out.textContent=input.value+'%';
    clearTimeout(delay);
    const command='set '+input.dataset.id+' '+input.value;
    delay=setTimeout(()=>post(command),130);
  };
  return {input,out,select};
});
window.updateScreens=displays=>{
  cards.forEach(({input,out,select},i)=>{
    const previous=Number(select.value);
    select.hidden=i===0||displays.length<3;
    if(i===1){
      select.replaceChildren(...displays.slice(1).map((d,j)=>new Option(t.screen+' '+(j+2),d.ID,false,d.ID===previous)));
    }
    const d=i===0?displays[0]:displays.find(d=>d.ID===Number(select.value));
    input.disabled=!d||d.Brightness<0;
    input.dataset.id=d?.ID||'';
    input.value=input.disabled?1:d.Brightness;
    out.textContent=!d?t.absent:input.disabled?t.displays:d.Brightness+'%';
  });
};
$('#settings').onclick=()=>post('settings');
window.addEventListener('focus',()=>post('status'));
post('status');

const pictures={};
function image(name){
  if(!pictures[name]){const p=new Image();p.src='assets/'+name;pictures[name]=p}
  return pictures[name];
}
function draw(c,name,...args){
  const p=image(name);
  if(p.naturalWidth)c.drawImage(p,...args);
}
function tickClock(){
  const now=new Date();
  document.querySelectorAll('.digit').forEach((el,i)=>{
    const digits=String(i?now.getMinutes():now.getHours()).padStart(2,'0');
    if(el.dataset.value===digits)return;
    const previous=el.dataset.value;
    el.textContent=el.dataset.value=digits;
    if(!previous||matchMedia('(prefers-reduced-motion: reduce)').matches)return;
    const flap=document.createElement('div');
    flap.textContent=previous;flap.className='flap';
    el.append(flap);flap.onanimationend=()=>flap.remove();
  });
  $('#date').textContent=now.toLocaleDateString(locale,{dateStyle:'full'});
  $('#sec').textContent=String(now.getSeconds()).padStart(2,'0')+' '+t.seconds;
}

let weather,fetching=false,lastQuery=0;
$('#city').value=prefs.get('city','Shanghai');
async function query(city){
  if(fetching||!city)return;
  fetching=true;
  $('#source').textContent=t.loading;
  try{
    const json=async url=>{
      const response=await fetch(url,{signal:AbortSignal.timeout(16000)});
      if(!response.ok)throw Error();
      return response.json();
    };
    const places=await json('https://geocoding-api.open-meteo.com/v1/search?count=1&language='+locale.split('-')[0]+'&name='+encodeURIComponent(city));
    const {latitude,longitude,name}=places.results[0];
    const data=await json('https://api.open-meteo.com/v1/forecast?timezone=auto&forecast_days=1&daily=sunrise,sunset&current=temperature_2m,weather_code,is_day,relative_humidity_2m,wind_speed_10m&latitude='+latitude+'&longitude='+longitude);
    weather={...data,name};
    prefs.set('city',city);
    const v=data.current,k=v.weather_code;
    weather.type=k>=95?'storm':k>=71&&k<=77||k===85||k===86?'snow':k>=51?'rain':k>=45?'fog':k===3?'cloud':k===2?'partly':'day';
    $('#temperature').textContent=Math.round(v.temperature_2m)+'°C';
    $('#sky').textContent=t[weather.type==='day'?'clear':weather.type];
    $('#report').textContent=t.humidity+' '+v.relative_humidity_2m+'%　'+t.wind+' '+Math.round(v.wind_speed_10m)+' km/h';
  }catch{
    weather=null;
    for(const id of ['temperature','sky','report'])$('#'+id).textContent='';
    $('#source').textContent=t.failed;
  }finally{lastQuery=Date.now();fetching=false}
}
$('form').onsubmit=e=>{e.preventDefault();query($('#city').value.trim())};
function weatherTime(){
  if(!weather||fetching)return;
  const time=new Date().toLocaleTimeString('en-GB',{timeZone:weather.timezone,hour:'2-digit',minute:'2-digit'});
  const minutes=s=>Number(s.slice(-5,-3))*60+Number(s.slice(-2));
  const now=minutes(time),rise=minutes(weather.daily.sunrise[0]||'06:00'),set=minutes(weather.daily.sunset[0]||'18:00');
  weather.night=now<rise||now>=set;
  const phase=weather.night?'night':now-rise<60?'morning':set-now<60?'dusk':'day';
  weather.photo=weather.type;
  if(['day','partly'].includes(weather.type))weather.photo=weather.night?'night':phase==='day'?weather.type:'twilight';
  $('#source').textContent=weather.name+' · '+t.local+' '+time+' · '+t[phase]+' · Open-Meteo';
}
function forecast(c,t){
  const scene=weather?.photo||'cloud',kind=weather?.type||'cloud';
  draw(c,scene+'.jpg',-10+9*Math.sin(t*.1),-4,532,262);
  if(weather?.night&&scene!=='night'){c.fillStyle='#06133499';c.fillRect(0,0,512,252)}
  const wind=weather?.current?.wind_speed_10m||8;
  c.globalAlpha=kind==='fog'?.7:kind==='day'?.15:.37;
  const x=t*(5+wind*.4)%512;
  draw(c,'mist.png',x,0,512,137);draw(c,'mist.png',x-512,0,512,137);
  c.globalAlpha=1;
  if(['snow','rain','storm'].includes(kind)){
    const snow=kind==='snow';
    for(let i=0;i<100;i++){
      const y=(t*(snow?27:235)*(1+i%7*.1)+i*i*23)%280-20;
      const x=(1024+i*137-y*wind*.012+Math.sin(i+t)*5)%512;
      c.beginPath();c.fillStyle=c.strokeStyle='#ffffff99';
      if(snow){c.arc(x,y,1+i%3*.45,0,7);c.fill()}
      else{c.moveTo(x,y);c.lineTo(x-wind*.16,y+11);c.stroke()}
    }
    if(kind==='storm'&&t%10<.8){c.fillStyle='rgba(200,218,255,'+.32*Math.sin((t%10)*3.92)+')';c.fillRect(0,0,512,252)}
  }
  const shade=c.createLinearGradient(0,0,380,0);
  shade.addColorStop(0,'#050e22df');shade.addColorStop(1,'#050e2200');
  c.fillStyle=shade;c.fillRect(0,0,512,252);
}
const fish=['clownfish','chromis','butterfly','yellow','tang','gramma','chromis','clownfish'].map((name,i)=>({
  name:name+'.png',x:52+55*i,y:60+(i*47)%100,vx:i%2?-28:28,vy:0,w:[60,33,51,48,68,46,36,49][i]
}));
let food=[];
function feed(x,y){
  for(let i=0;i<5;i++)food.push({x:Math.min(480,Math.max(32,x+Math.random()*34-17)),y:Math.min(186,Math.max(17,y+Math.random()*10)),speed:9+8*Math.random()});
  food=food.slice(-35);
}
$('#feed').onclick=()=>feed(256,18);
$('#tank canvas').onclick=e=>feed(e.offsetX*512/e.target.clientWidth,e.offsetY*252/e.target.clientHeight);
function aquarium(c,t,dt){
  draw(c,'aquarium.jpg',0,0,512,252);
  const wave=x=>Math.sin(t*1.65-x*.023)+.36*Math.sin(t*2.7+x*.041);
  function plant(x,y,h,name){
    c.save();c.translate(x,y);c.transform(1,0,-wave(x)*.087,1,0,0);
    draw(c,name+'.png',-h*.45,-h,h*.9,h);c.restore();
  }
  for(const p of [[22,215,132,'grass'],[51,219,75,'fern'],[208,210,90,'grass'],[249,215,63,'fern'],[312,212,90,'grass'],[342,216,74,'coral'],[488,217,119,'grass']])plant(...p);
  c.strokeStyle='#92c6cf88';c.lineWidth=2;
  c.beginPath();c.moveTo(500,0);c.lineTo(500,151);c.lineTo(479,205);c.stroke();
  c.fillStyle='#21313d';c.fillRect(466,197,23,20);c.fillRect(453,202,18,4);
  c.fillStyle='#70fbfd';c.fillRect(484,199,2,2);
  c.lineWidth=.6;c.strokeStyle='#c2fbffcb';
  for(let i=0;i<43;i++){
    const y=202-(t*(50+i%5*5)+i*31.4)%191;
    c.beginPath();c.arc(460+5*wave(i*70)+(202-y)*.04*Math.sin(i+t),y,.7+i%4*.43,0,7);c.stroke();
  }
  c.globalAlpha=.38;
  draw(c,'caustics.png',-52+wave(4)*26,191,620,72);
  draw(c,'caustics.png',-52+wave(8)*27,6,620,10);
  c.globalAlpha=1;
  for(let i=0;i<6;i++){
    const phase=t*.22+i*1.8;
    c.save();c.translate(46+i*81+21*Math.sin(phase),231+8*Math.cos(phase));
    c.scale(Math.tanh(Math.cos(phase)*5),1);
    c.strokeStyle='#eefbf6bd';
    for(let j=0;j<7;j++){
      c.beginPath();c.moveTo(j*1.2-4,0);c.lineTo(j*1.2-4+Math.sin(j+t*8),4);c.stroke();
      c.fillStyle='#f0ffffb9';c.beginPath();c.ellipse(4-j*2,Math.pow(j/4,2)-1,j?1.9:4,2.7-j*.25,0,0,7);c.fill();
    }
    c.fillStyle='#182331';c.fillRect(5,-2,1.3,1.3);
    for(const dir of [-1,1]){c.beginPath();c.moveTo(7,-1);c.quadraticCurveTo(13,-6,19,dir*4+wave(i));c.stroke()}
    c.restore();
  }
  food=food.filter(p=>(p.y+=p.speed*dt)<204);
  fish.forEach((f,i)=>{
    const nearest=food.slice().sort((a,b)=>Math.hypot(a.x-f.x,a.y-f.y)-Math.hypot(b.x-f.x,b.y-f.y))[0];
    let vx=(f.x<45?1:f.x>467?-1:Math.sign(f.vx))*(24+i*3),vy=57+i%5*24+18*Math.sin(t*.8+i)-f.y;
    if(nearest){
      const dx=nearest.x-f.x,dy=nearest.y-f.y,d=Math.hypot(dx,dy)||1;
      vx=86*dx/d;vy=86*dy/d;
      if(d<f.w*.42)food.splice(food.indexOf(nearest),1);
    }
    const blend=1-Math.exp(-dt*5);
    f.vx+=(vx-f.vx)*blend;f.vy+=(vy-f.vy)*blend;
    f.x=Math.max(34,Math.min(478,f.x+f.vx*dt));f.y=Math.max(32,Math.min(191,f.y+f.vy*dt));
    const p=image(f.name);
    if(!p.naturalWidth)return;
    const h=f.w*p.naturalHeight/p.naturalWidth;
    c.save();c.translate(f.x,f.y);c.scale(Math.sign(f.vx)*Math.min(1,.2+Math.abs(f.vx)/26),1);
    c.rotate(f.vy*.005);
    c.drawImage(p,p.naturalWidth*.2,0,p.naturalWidth*.8,p.naturalHeight,-f.w*.3,-h/2,f.w*.8,h);
    c.translate(-f.w*.3,0);c.rotate(.12*Math.sin(t*9+i));
    c.drawImage(p,0,0,p.naturalWidth*.2,p.naturalHeight,-f.w*.2,-h/2,f.w*.2,h);
    c.restore();
  });
  plant(57,226,64,'coral');plant(174,227,48,'fern');plant(373,226,45,'fern');
  for(const p of food){c.beginPath();c.arc(p.x,p.y,2.3,0,7);c.fillStyle='#f7b264';c.fill()}
}
let page,lastFrame=0;
function select(next){
  page=next;prefs.set('page',page);
  document.querySelectorAll('section').forEach(el=>el.hidden=el.id!==page);
  document.querySelectorAll('nav button').forEach(el=>el.classList.toggle('selected',el.dataset.page===page));
  tick();
}
function tick(){
  if(page==='clock')tickClock();
  if(page==='weather'){
    if(Date.now()-lastQuery>900000)query(prefs.get('city','Shanghai'));
    weatherTime();
  }
}
function animate(ms){
  requestAnimationFrame(animate);
  if(document.hidden||page==='clock'||ms-lastFrame<38)return;
  const dt=Math.min(.08,(ms-lastFrame)/1000);lastFrame=ms;
  const c=$('#'+page+' canvas').getContext('2d');
  c.setTransform(2,0,0,2,0,0);
  (page==='tank'?aquarium:forecast)(c,ms/1000,dt);
}
document.querySelectorAll('nav button').forEach(b=>b.onclick=()=>select(b.dataset.page));
select(prefs.get('page','clock'));
setInterval(tick,1000);
requestAnimationFrame(animate);
