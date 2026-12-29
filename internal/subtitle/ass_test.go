package subtitle

import "testing"

func TestStylesAndClock(t *testing.T) {
	s := Parse([]byte(`[Script Info]
PlayResX: 640
PlayResY: 360
[V4+ Styles]
Style: Default,Arial,30,&H0000FFFF,&H00FFFFFF,&H000000FF,&H00000000,-1,0,0,0,100,100,0,0,1,2,0,2,10,10,20,1
[Events]
Dialogue: 1,0:00:01.20,0:00:02.00,Default,,0,0,0,,{\an8\pos(320,40)}First,\Nsecond
Dialogue: 0,0:00:00.00,0:00:04.20,Default,,0,0,0,,{\move(10,50,430,50)}Moving
`))
	if s == nil || s.Partial || len(s.At(1199)) != 1 || len(s.At(1200)) != 2 || len(s.At(2000)) != 1 || len(s.At(4200)) != 0 {
		t.Fatalf("%+v", s)
	}
	a := s.At(1200)
	if a[0].X != 130 || a[1].Text != "First,\nsecond" || a[1].Y != 40 || a[1].Align != 8 || a[1].Color != 0xffff00 || a[1].Outline != 2 || !a[1].Bold {
		t.Fatalf("%+v", a)
	}
	if len(s.At(0)) != 1 || len(s.At(1200)) != 2 {
		t.Fatal("seek")
	}
}
func TestMalformed(t *testing.T) {
	for _, v := range []string{"not ass", "[Events]\nDialogue: bad", "[Events]\nDialogue: 0,0:00:01.00,0:00:00.50,Default,,0,0,0,,Bad"} {
		if Parse([]byte(v)) != nil {
			t.Fatal(v)
		}
	}
}
