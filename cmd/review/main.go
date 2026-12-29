package main
import("bytes";"encoding/json";"flag";"fmt";"io";"os";"github.com/SemperSupra/stellar-chronodynamics/f3review")
func run()error{
 path:=flag.String("input","","bounded JSON input");flag.Parse();if *path==""||flag.NArg()!=0{return fmt.Errorf("require -input FILE")}
 f,e:=os.Open(*path);if e!=nil{return e};defer f.Close()
 b,e:=io.ReadAll(io.LimitReader(f,1048577));if e!=nil{return e};if len(b)>1048576{return fmt.Errorf("input too large")}
 d:=json.NewDecoder(bytes.NewReader(b));d.DisallowUnknownFields();var in f3review.Input;if e=d.Decode(&in);e!=nil{return e};if d.Decode(new(any))!=io.EOF{return fmt.Errorf("trailing input")}
 r,e:=f3review.Run(in);if e!=nil{return e};enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ");return enc.Encode(r)
}
func main(){if e:=run();e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
