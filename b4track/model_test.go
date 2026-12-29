package b4track
import("math";"testing";"github.com/SemperSupra/stellar-chronodynamics/b3track")
func row(t,lum float64,phase int)b3track.Row{return b3track.Row{AgeYears:t,LogT:math.Log10(5780),LogL:math.Log10(lum),Phase:phase}}
func near(t *testing.T,got,want float64){t.Helper();if math.Abs(got-want)>1e-8*math.Max(1,math.Abs(want)){t.Fatalf("got %g want %g",got,want)}}
func TestAnalyticCrossing(t *testing.T){
 // Solar-temp radii at L=0.25 and 4 (ratio of sqrt(L)=0.5->2).
 // With 1 AU orbit outer edge enters when sqrt(L)=sqrt(.356);
 // inner exits when sqrt(L)=sqrt(1.107). Their affine radius
 // interpolants correspond exactly to affine sqrt(L).
 got,e:=Solve([]b3track.Row{row(100,0.25,0),row(200,4,0)},1,1,"synthetic");if e!=nil{t.Fatal(e)}
 if len(got.Windows)!=1||got.EligibleIntervals!=1{t.Fatalf("%+v",got)}
 enter:=100+100*(math.Sqrt(.356)-.5)/1.5
 exit:=100+100*(math.Sqrt(1.107)-.5)/1.5
 near(t,got.Windows[0].EnterYear,enter);near(t,got.Windows[0].ExitYear,exit)
 near(t,got.InterpolatedDwellYears,exit-enter);near(t,got.LongestInterpolatedDwellYears,exit-enter)
}
func TestUnknownBreaksContinuity(t *testing.T){
 rows:=[]b3track.Row{row(100,1,0),row(110,1,0),row(120,1,2),row(130,1,0),row(140,1,0),row(900,1,0)}
 got,e:=Solve(rows,1,.1,"synthetic");if e!=nil{t.Fatal(e)}
 if got.EligibleIntervals!=2||got.UnknownMSIntervals!=1||got.ExcludedPhaseIntervals!=2{t.Fatalf("%+v",got)}
 near(t,got.InterpolatedDwellYears,20);near(t,got.LongestInterpolatedDwellYears,10)
 near(t,got.UnknownMSYears,760);near(t,got.ExcludedPhaseYears,20)
}
func TestReverseAndContiguous(t *testing.T){
 r:=[]b3track.Row{row(100,4,0),row(200,1,0),row(300,.25,0)}
 got,e:=Solve(r,1,1,"synthetic");if e!=nil{t.Fatal(e)}
 enter:=100+100*(2-math.Sqrt(1.107))
 exit:=200+100*(1-math.Sqrt(.356))/.5
 near(t,got.InterpolatedDwellYears,exit-enter);near(t,got.LongestInterpolatedDwellYears,exit-enter)
 if len(got.Windows)!=2{t.Fatal("expected adjacent windows")}
}
func TestDomainAndInvalid(t *testing.T){
 a,b:=row(100,1,0),row(200,1,0);b.LogT=math.Log10(8000)
 got,e:=Solve([]b3track.Row{a,b},1,1,"synthetic");if e!=nil{t.Fatal(e)}
 if got.UnknownMSIntervals!=1||got.InterpolatedDwellYears!=0{t.Fatal(got)}
 for _,x:=range []float64{0,-1,math.NaN(),math.Inf(1)}{if _,e=Solve([]b3track.Row{a,b},x,1,"synthetic");e==nil{t.Fatalf("accepted orbit %v",x)}}
 for _,x:=range []float64{0,-1,16,math.NaN(),math.Inf(1)}{if _,e=Solve([]b3track.Row{a,b},1,x,"synthetic");e==nil{t.Fatalf("accepted gap %v",x)}}
 if _,e=Solve([]b3track.Row{b,a},1,1,"synthetic");e==nil{t.Fatal("accepted reversed ages")}
}
func TestOutsideAndPointTouch(t *testing.T){
 got,e:=Solve([]b3track.Row{row(100,4,0),row(200,4,0)},1,1,"synthetic");if e!=nil{t.Fatal(e)}
 if len(got.Windows)!=0||got.InterpolatedDwellYears!=0{t.Fatal(got)}
 // The primitive's closed inequalities admit isolated endpoint contact.
 a,b,ok:=clip(2,1,1,true);if !ok||a!=1||b!=1{t.Fatalf("%g %g %t",a,b,ok)}
}
