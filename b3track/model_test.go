package b3track
import("fmt";"math";"strings";"testing")
func TestSyntheticSampleIntersection(t *testing.T){
 rows:=[]Row{{1e6,math.Log10(5780),0,-1},{1e7,math.Log10(5780),math.Log10(.81),0},{1e8,math.Log10(5780),0,0},{1e9,math.Log10(5780),math.Log10(1.21),0},{1e10,math.Log10(5780),0,2}}
 r,e:=Analyze(rows,1.2,"synthetic");if e!=nil{t.Fatal(e)}
 if r.Rows!=5||r.MainSequenceRows!=3||r.InsideRows!=3||r.EligibleRows!=3||r.UnknownMainSequenceRows!=0||r.SampleIntersectionStatus!="NONEMPTY_SAMPLED_INTERSECTION"{t.Fatalf("%+v",r)}
 if math.Abs(*r.SampleIntersectionInnerAU-math.Sqrt(1.21/1.107))>1e-10||math.Abs(*r.SampleIntersectionOuterAU-math.Sqrt(.81/.356))>1e-10||r.BothEndpointsInsideYears!=990000000||r.LongestBothEndpointsInsideYears!=990000000{t.Fatalf("%+v",r)}
}
func TestUnknownMSBlocksIntersection(t *testing.T){
 rows:=[]Row{{1e6,math.Log10(5780),0,0},{1e7,math.Log10(8000),0,0},{1e8,math.Log10(5780),0,0}}
 r,e:=Analyze(rows,1,"synthetic");if e!=nil{t.Fatal(e)}
 if r.UnknownMainSequenceRows!=1||r.EligibleRows!=2||r.SampleIntersectionStatus!="UNKNOWN"||r.SampleIntersectionInnerAU!=nil||r.BothEndpointsInsideYears!=0{t.Fatalf("%+v",r)}
}
func TestEmptyOverlap(t *testing.T){
 r,e:=Analyze([]Row{{1e6,math.Log10(5780),-1,0},{1e7,math.Log10(5780),1,0}},1,"synthetic")
 if e!=nil||r.SampleIntersectionStatus!="EMPTY_SAMPLED_INTERSECTION"||r.InsideRows!=0{t.Fatalf("%+v %v",r,e)}
}
func TestParseControls(t *testing.T){
 h:="# star_age log_L log_Teff phase\n"
 good:=h+"1000 0 3.76 -1\n10000 0.1 3.77 0\n"
 r,e:=Parse(strings.NewReader(good));if e!=nil||len(r)!=2||r[1].Phase!=0||r[1].LogL!=.1{t.Fatalf("%v %v",r,e)}
 for i,s:=range []string{"10000 0 3.7 0",h+"1 0 3.7 0",h+"10 0 3.7 0\n9 0 3.7 0",h+"10 0 3.7 0\n10 0 3.7 0",h+"1 0 3.7 0\n10 0 3.7 .5",h+"1 0 3.7 0\n10 NaN 3.7 0",h+"1 0 3.7 0\n10 0 3.7",h+"1 0 3.7 0\n"+h+"2 0 3.7 0","# star_age log_L log_Teff\n1 0 3.7\n2 0 3.7",h+"1 0 3.7 0\n10 0 Inf 0"}{
  t.Run(fmt.Sprint(i),func(t *testing.T){if _,e:=Parse(strings.NewReader(s));e==nil{t.Fatal("unexpected success")}})
 }
}
