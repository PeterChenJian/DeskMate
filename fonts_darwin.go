package main

import _ "embed"

//go:embed fonts/NotoSansCJK-Regular.ttc
var macCJK string

func init() { bundledCJK = macCJK }
