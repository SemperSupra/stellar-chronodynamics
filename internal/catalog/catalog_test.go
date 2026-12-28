package catalog
import(
 "crypto/sha256"
 "encoding/hex"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)
const example="pl_name,hostname,sy_snum,cb_flag,st_age,st_ageerr1,st_ageerr2,st_lum,st_lumerr1,st_lumerr2,pl_orbsmax,pl_orbsmaxerr1,pl_orbsmaxerr2,pl_rade,pl_radeerr1,pl_radeerr2,pl_insol,pl_insolerr1,pl_insolerr2\nSYNTH b,SYNTH,1,0,5,1,-1,-1,.1,-.2,.1,.02,-.01,1,.1,-.1,1,.2,-.2\nSYNTH c,SYNTH,1,0,,,,,,,,,,2,.3,-.2,,,\n"
func TestParseSyntheticFormat(t *testing.T) {
 got,err:=Parse([]byte(example),time.Date(2026,12,28,0,0,0,0,time.UTC));if err!=nil{t.Fatal(err)}
 if len(got.Systems)!=1||len(got.Systems[0].Planets)!=2{t.Fatalf("wrong counts: %+v",got)}
 if got.Systems[0].Planets[1].InsolationEarth.Value!=nil{t.Fatal("missing measurement was invented")}
 h:=sha256.Sum256([]byte(example));if got.Source.RawSHA256!=hex.EncodeToString(h[:]){t.Fatal("hash mismatch")}
 if got.EvidenceGrade!="NASA_ARCHIVE_COMPOSITE_PARAMETERS"{t.Fatal("wrong grade")}
 if strings.Contains(got.Limitations[0],"verified life"){t.Fatal("unsupported interpretation")}
}
func TestRejectInvalidAndDuplicate(t *testing.T) {
 for _,raw:=range []string{"", "pl_name,hostname\nx,y\n", example+"SYNTH b,SYNTH,1,0,,,,,,,,,,,,,,,\n",strings.Replace(example,"SYNTH b,SYNTH","SYNTH b,,",1),strings.Replace(example,".1,.02,-.01","NaN,.02,-.01",1)} {
  if _,err:=Parse([]byte(raw),time.Now());err==nil{t.Errorf("accepted corrupt CSV: %q",raw)}
 }
}
func TestEndpointPinned(t *testing.T) {
 if !strings.HasPrefix(Endpoint(),"https://exoplanetarchive.ipac.caltech.edu/TAP/sync?"){t.Fatal("unexpected provider")}
 if !strings.Contains(Endpoint(),"pscomppars"){t.Fatal("wrong table")}
}
func TestFetchRejectsNonNASA(t *testing.T) {
 s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.Write([]byte(example))}))
 defer s.Close()
 client:=s.Client()
 client.Transport=&rewriteTransport{original:client.Transport,target:s.URL}
 if _,err:=Fetch(client);err==nil{t.Fatal("trusted redirected non NASA endpoint")}
}
type rewriteTransport struct {original http.RoundTripper;target string}
func (r *rewriteTransport)RoundTrip(req *http.Request)(*http.Response,error){
 request:=req.Clone(req.Context());request.URL.Scheme="http";request.URL.Host=strings.TrimPrefix(r.target,"http://")
 return r.original.RoundTrip(request)
}
