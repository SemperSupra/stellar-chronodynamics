// Package catalog imports a bounded, provenance-preserving subset of the NASA
// Exoplanet Archive composite table. It does NOT certify planetary habitability.
package catalog

import (
 "bytes"
 "crypto/sha256"
 "encoding/csv"
 "encoding/hex"
 "errors"
 "fmt"
 "io"
 "math"
 "net/http"
 "net/url"
 "sort"
 "strconv"
 "strings"
 "time"
)

const BaseURL = "https://exoplanetarchive.ipac.caltech.edu/TAP/sync"
const Query = "select pl_name,hostname,sy_snum,cb_flag,st_age,st_ageerr1,st_ageerr2,st_lum,st_lumerr1,st_lumerr2,pl_orbsmax,pl_orbsmaxerr1,pl_orbsmaxerr2,pl_rade,pl_radeerr1,pl_radeerr2,pl_insol,pl_insolerr1,pl_insolerr2 from pscomppars where hostname in ('TRAPPIST-1','LHS 1140','GJ 1002') order by hostname,pl_name"
const MaxCSVBytes = 2 << 20

var columns = []string{"pl_name","hostname","sy_snum","cb_flag","st_age","st_ageerr1","st_ageerr2","st_lum","st_lumerr1","st_lumerr2","pl_orbsmax","pl_orbsmaxerr1","pl_orbsmaxerr2","pl_rade","pl_radeerr1","pl_radeerr2","pl_insol","pl_insolerr1","pl_insolerr2"}

type Measure struct {
 Value *float64 `json:"value"`
 ErrPlus *float64 `json:"err_plus"`
 ErrMinus *float64 `json:"err_minus"`
 Unit string `json:"unit"`
 SourceColumn string `json:"source_column"`
}
type Planet struct {
 Name string `json:"name"`
 SemiMajorAxisAU Measure `json:"semi_major_axis_au"`
 RadiusEarth Measure `json:"radius_earth"`
 InsolationEarth Measure `json:"insolation_earth"`
}
type System struct {
 Host string `json:"host"`
 NumberOfStars *int `json:"number_of_stars"`
 CircumbinaryFlag *int `json:"circumbinary_flag"`
 AgeGyr Measure `json:"stellar_age_gyr"`
 LuminosityLogSolar Measure `json:"luminosity_log10_solar"`
 Planets []Planet `json:"planets"`
}
type Source struct {
 Catalog string `json:"catalog"`
 Table string `json:"table"`
 Query string `json:"query"`
 URL string `json:"url"`
 RetrievedUTC string `json:"retrieved_utc"`
 RawSHA256 string `json:"raw_sha256"`
 RawBytes int `json:"raw_bytes"`
 Provenance string `json:"provenance"`
}
type Snapshot struct {
 SchemaVersion string `json:"schema_version"`
 EvidenceGrade string `json:"evidence_grade"`
 Source Source `json:"source"`
 Systems []System `json:"systems"`
 Limitations []string `json:"limitations"`
}

func Endpoint() string {
 q:=url.Values{}
 q.Set("query",Query)
 q.Set("format","csv")
 return BaseURL+"?"+q.Encode()
}
// Fetch is deliberately restricted to the canonical archive endpoint and a
// fixed whitelisted query. Never allow arbitrary redirects to arbitrary hosts.
func Fetch(client *http.Client) ([]byte,error) {
 if client==nil {client=&http.Client{Timeout:25*time.Second}}
 req,err:=http.NewRequest(http.MethodGet,Endpoint(),nil)
 if err!=nil{return nil,err}
 req.Header.Set("Accept","text/csv")
 req.Header.Set("User-Agent","stellar-chronodynamics/0.1 (public research reproducibility)")
 res,err:=client.Do(req)
 if err!=nil{return nil,err}
 defer res.Body.Close()
 if res.Request==nil||res.Request.URL.Scheme!="https"||res.Request.URL.Host!="exoplanetarchive.ipac.caltech.edu" {return nil,errors.New("redirect left approved NASA host")}
 if res.StatusCode!=http.StatusOK {return nil,fmt.Errorf("NASA TAP HTTP %d",res.StatusCode)}
 raw,err:=io.ReadAll(io.LimitReader(res.Body,MaxCSVBytes+1))
 if err!=nil{return nil,err}
 if len(raw)==0||len(raw)>MaxCSVBytes{return nil,errors.New("empty or oversized NASA TAP response")}
 return raw,nil
}
func number(s string)(*float64,error) {
 s=strings.TrimSpace(s)
 if s==""||strings.EqualFold(s,"null"){return nil,nil}
 f,e:=strconv.ParseFloat(s,64)
 if e!=nil||math.IsNaN(f)||math.IsInf(f,0){return nil,fmt.Errorf("invalid finite number %q",s)}
 return &f,nil
}
func integer(s string)(*int,error){
 x,err:=number(s);if err!=nil||x==nil{return nil,err}
 if *x!=math.Trunc(*x)||*x<0||*x>100{return nil,fmt.Errorf("invalid positive integer %v",*x)}
 n:=int(*x);return &n,nil
}
func measure(r map[string]string,col,unit string)(Measure,error){
 v,e:=number(r[col]);if e!=nil{return Measure{},fmt.Errorf("%s: %w",col,e)}
 plus,e:=number(r[col+"err1"]);if e!=nil{return Measure{},fmt.Errorf("%serr1: %w",col,e)}
 minus,e:=number(r[col+"err2"]);if e!=nil{return Measure{},fmt.Errorf("%serr2: %w",col,e)}
 return Measure{Value:v,ErrPlus:plus,ErrMinus:minus,Unit:unit,SourceColumn:col},nil
}
// Parse enforces schema, preserves null measurements, prevents duplicate
// planet rows, and uses no speculative default or computed substitutes.
func Parse(raw []byte,at time.Time)(Snapshot,error){
 if len(raw)==0||len(raw)>MaxCSVBytes{return Snapshot{},errors.New("invalid archive payload length")}
 cr:=csv.NewReader(bytes.NewReader(raw))
 cr.FieldsPerRecord=-1
 records,err:=cr.ReadAll()
 if err!=nil{return Snapshot{},fmt.Errorf("CSV: %w",err)}
 if len(records)<2{return Snapshot{},errors.New("NASA CSV contains no planets")}
 headers:=map[string]int{}
 for i,k:=range records[0]{k=strings.TrimSpace(k);if _,exists:=headers[k];exists{return Snapshot{},fmt.Errorf("duplicate CSV column %q",k)};headers[k]=i}
 for _,k:=range columns{if _,ok:=headers[k];!ok{return Snapshot{},fmt.Errorf("missing required CSV column %q",k)}}
 h:=sha256.Sum256(raw)
 result:=Snapshot{SchemaVersion:"0.1",EvidenceGrade:"NASA_ARCHIVE_COMPOSITE_PARAMETERS",Source:Source{
  Catalog:"NASA Exoplanet Archive",Table:"pscomppars",Query:Query,URL:Endpoint(),RetrievedUTC:at.UTC().Format(time.RFC3339),RawSHA256:hex.EncodeToString(h[:]),RawBytes:len(raw),Provenance:"Composite values may originate from different publications; no single-source model consistency asserted.",
 },Systems:[]System{},Limitations:[]string{
  "Catalog-reported parameters are not evidence of extraterrestrial life or actual habitability.",
  "Composite stellar and planetary parameters can mix different literature sources.",
  "Nulls remain null; an absent age, semimajor axis, or luminosity cannot be silently inferred.",
  "A present-day catalog snapshot does not reconstruct historical or future habitability.",
 }}
 lookup:=map[string]int{};seen:=map[string]bool{}
 for n,cells:=range records[1:] {
  if len(cells)!=len(records[0]) {return Snapshot{},fmt.Errorf("row %d width mismatch",n+2)}
  row:=map[string]string{};for k,i:=range headers{row[k]=strings.TrimSpace(cells[i])}
  host,name:=row["hostname"],row["pl_name"]
  if host==""||name==""{return Snapshot{},fmt.Errorf("row %d missing identity",n+2)}
  if seen[host+"|"+name] {return Snapshot{},fmt.Errorf("duplicate planet %s",name)}
  seen[host+"|"+name]=true
  age,e:=measure(row,"st_age","Gyr");if e!=nil{return Snapshot{},e}
  lum,e:=measure(row,"st_lum","log10(solar luminosity)");if e!=nil{return Snapshot{},e}
  sma,e:=measure(row,"pl_orbsmax","AU");if e!=nil{return Snapshot{},e}
  radius,e:=measure(row,"pl_rade","Earth radii");if e!=nil{return Snapshot{},e}
  insol,e:=measure(row,"pl_insol","Earth flux");if e!=nil{return Snapshot{},e}
  snum,e:=integer(row["sy_snum"]);if e!=nil{return Snapshot{},e}
  cb,e:=integer(row["cb_flag"]);if e!=nil{return Snapshot{},e}
  if sma.Value!=nil&&*sma.Value<=0{return Snapshot{},fmt.Errorf("%s invalid axis",name)}
  if radius.Value!=nil&&*radius.Value<=0{return Snapshot{},fmt.Errorf("%s invalid radius",name)}
  if insol.Value!=nil&&*insol.Value<0{return Snapshot{},fmt.Errorf("%s invalid insolation",name)}
  ix,exists:=lookup[host]
  if !exists {ix=len(result.Systems);lookup[host]=ix
   result.Systems=append(result.Systems,System{Host:host,NumberOfStars:snum,CircumbinaryFlag:cb,AgeGyr:age,LuminosityLogSolar:lum,Planets:[]Planet{}})
  }
  result.Systems[ix].Planets=append(result.Systems[ix].Planets,Planet{Name:name,SemiMajorAxisAU:sma,RadiusEarth:radius,InsolationEarth:insol})
 }
 sort.Slice(result.Systems,func(i,j int)bool{return result.Systems[i].Host<result.Systems[j].Host})
 for i:=range result.Systems{sort.Slice(result.Systems[i].Planets,func(a,b int)bool{return result.Systems[i].Planets[a].Name<result.Systems[i].Planets[b].Name})}
 return result,nil
}
