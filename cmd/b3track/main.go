package main
import("encoding/json";"flag";"fmt";"os";"github.com/SemperSupra/stellar-chronodynamics/b3track")
func main(){
 f:=flag.String("input","","MIST track path");orbit:=flag.Float64("orbit",0,"scenario fixed orbit AU");flag.Parse()
 if *f==""||flag.NArg()!=0{fmt.Fprintln(os.Stderr,"require -input and positive -orbit");os.Exit(2)}
 src,e:=os.Open(*f);if e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)};defer src.Close()
 info,e:=src.Stat();if e!=nil||!info.Mode().IsRegular()||info.Size()>6*1024*1024{fmt.Fprintln(os.Stderr,"not bounded regular file");os.Exit(1)}
 rows,e:=b3track.Parse(src);if e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}
 r,e:=b3track.Analyze(rows,*orbit,"caller-supplied MIST-format model track");if e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}
 enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ");if e=enc.Encode(r);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}
}
