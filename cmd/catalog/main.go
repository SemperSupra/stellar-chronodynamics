// Bounded NASA catalog snapshot command. Live network is opt-in.
package main
import(
 "encoding/json"
 "flag"
 "fmt"
 "os"
 "path/filepath"
 "time"
 "github.com/SemperSupra/stellar-chronodynamics/internal/catalog"
)
func main(){
 live:=flag.Bool("live",false,"fetch fixed NASA Exoplanet Archive query")
 input:=flag.String("input","","offline CSV file (explicitly synthetic/test unless verified source)")
 out:=flag.String("out",".local/catalog","output directory")
 flag.Parse()
 if *live==(*input!=""){fmt.Fprintln(os.Stderr,"specify exactly one of -live or -input");os.Exit(2)}
 var raw []byte
 var err error
 if *live{raw,err=catalog.Fetch(nil)}else{raw,err=os.ReadFile(*input)}
 if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 snap,err:=catalog.Parse(raw,time.Now().UTC())
 if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 if *live{snap.EvidenceGrade="NASA_ARCHIVE_COMPOSITE_PARAMETERS";snap.Source.Catalog="NASA Exoplanet Archive";snap.Source.Table="pscomppars";snap.Source.Query=catalog.Query;snap.Source.URL=catalog.Endpoint();snap.Source.Provenance="Authenticated live HTTPS archive response; composite values may use heterogeneous published sources."}else{snap.EvidenceGrade="UNVERIFIED_OFFLINE_CSV";snap.Source.Provenance="Offline input unverified; no authenticated NASA retrieval."}
 if err=os.MkdirAll(*out,0755);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 if err=os.WriteFile(filepath.Join(*out,"raw.csv"),raw,0644);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 b,err:=json.MarshalIndent(snap,"","  ");if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 if err=os.WriteFile(filepath.Join(*out,"catalog.json"),append(b,'\n'),0644);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 count:=0;for _,s:=range snap.Systems{count+=len(s.Planets)}
 fmt.Printf("catalog %s: %d systems, %d planets, raw sha256=%s\n",snap.EvidenceGrade,len(snap.Systems),count,snap.Source.RawSHA256)
 if *live&&(count<7||len(snap.Systems)<1){fmt.Fprintln(os.Stderr,"insufficient expected NASA cohort");os.Exit(1)}
}
