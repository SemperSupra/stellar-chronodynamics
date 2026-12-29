package reach
import("math";"testing";"reflect")
func TestGeometry(t *testing.T){
 for _,c:=range []struct{a,b,d float64}{{0,0,3},{0,90,5},{0,180,7}}{
  r,e:=Run(Input{Positions:[]Position{{"A",ptr(c.a),ptr(0),ptr(4),ptr(.2),ptr(-.1)},{"B",ptr(c.b),ptr(0),ptr(3),ptr(.1),ptr(-.3)}},SpeedFractionC:.1})
  // For equal direction, separation of 4 and 3 pc is 1.
  want:=c.d;if c.b==0{want=1}
  if e!=nil||math.Abs(*r.Pairs[0].DistancePC-want)>1e-12||math.Abs(*r.Pairs[0].ScenarioYears-want*LightYearsPerParsec/.1)>1e-10{t.Fatal(r,e)}
  if *r.Pairs[0].RadialLowerLY > *r.Pairs[0].DistanceLY || *r.Pairs[0].RadialUpperLY < *r.Pairs[0].DistanceLY{t.Fatal("interval")}
 }
}
func TestUnknownAndReplay(t *testing.T){
 in:=Input{[]Position{{Host:"A"},{Host:"B",RA:ptr(0),Dec:ptr(0),Distance:ptr(3)}},.1}
 a,e:=Run(in);b,f:=Run(in);if e!=nil||f!=nil||!reflect.DeepEqual(a,b)||a.Pairs[0].Status!="UNKNOWN"||a.Pairs[0].DistancePC!=nil{t.Fatal(a,e)}
}
func TestInvalid(t *testing.T){
 for _,p:=range []Position{{Host:"B",RA:ptr(-1)},{Host:"B",Dec:ptr(91)},{Host:"B",Distance:ptr(0)},{Host:"B",ErrMinus:ptr(1)},{Host:"A"},{Host:"B",Distance:ptr(1),ErrMinus:ptr(-2)}}{
  if _,e:=Run(Input{[]Position{{Host:"A"},p},.1});e==nil{t.Fatal(p)}
 }
 for _,v:=range []float64{0,1,math.NaN(),math.Inf(1)}{if _,e:=Run(Input{[]Position{{Host:"A"},{Host:"B"}},v});e==nil{t.Fatal(v)}}
}
