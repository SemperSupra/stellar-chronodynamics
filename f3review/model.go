// Package f3review implements a deterministic, explicitly operator-directed
// review ledger for fictional story candidates; it does not authenticate
// operators, learn preferences automatically, or validate scientific claims.
package f3review

import (
 "fmt"
 "sort"
 "strings"
)

const (
 MaxCandidates = 1000
 MaxDecisions = 4000
 MaxRefs = 16
 MaxKinds = 64
 MaxDay = 1000000
 SyntheticMode = "SYNTHETIC_OPERATOR_FIXTURE"
 CallerMode = "CALLER_SUPPLIED_UNVERIFIED"
 Pending = "PENDING"
 Accepted = "ACCEPTED"
 Rejected = "REJECTED"
)

// WitnessRef is a caller-provided stable source locator, not an authenticated
// source. Day and zero-based Index refer to the original event record.
type WitnessRef struct {
 Source string `json:"source"`
 Day int `json:"day"`
 Index int `json:"index"`
}
type Candidate struct {
 ID string `json:"id"`
 Day int `json:"day"`
 Kind string `json:"kind"`
 Text string `json:"text"`
 Witnesses []WitnessRef `json:"witnesses"`
 EvidenceClass string `json:"evidence_class"`
}
type Preferences struct {
 Origin string `json:"origin"`
 PriorityKinds []string `json:"priority_kinds"`
 AvoidKinds []string `json:"avoid_kinds"`
}
type Decision struct {
 Sequence int `json:"sequence"`
 CandidateID string `json:"candidate_id"`
 Action string `json:"action"`
 ExpectedRevision int `json:"expected_revision"`
 ExpectedText string `json:"expected_text"`
 EditedText string `json:"edited_text,omitempty"`
 Reason string `json:"reason"`
 Actor string `json:"actor"`
}
type Input struct {
 ReviewMode string `json:"review_mode"`
 Candidates []Candidate `json:"candidates"`
 Preferences Preferences `json:"preferences"`
 Decisions []Decision `json:"decisions"`
}
type ReviewItem struct {
 Candidate Candidate `json:"candidate"`
 Score int `json:"score"`
 Status string `json:"status"`
 Revision int `json:"revision"`
 Wording string `json:"wording"`
 WordingClass string `json:"wording_class"`
}
type Revision struct {
 Decision Decision `json:"decision"`
 BeforeStatus string `json:"before_status"`
 AfterStatus string `json:"after_status"`
 BeforeText string `json:"before_text"`
 AfterText string `json:"after_text"`
 ResultRevision int `json:"result_revision"`
 Witnesses []WitnessRef `json:"witnesses"`
}
type Result struct {
 ReviewMode string `json:"review_mode"`
 Preferences Preferences `json:"preferences"`
 Pending []ReviewItem `json:"pending"`
 Accepted []ReviewItem `json:"accepted"`
 Rejected []ReviewItem `json:"rejected"`
 Revisions []Revision `json:"revisions"`
 Limitation string `json:"limitation"`
}

func present(s string,n int) bool { return strings.TrimSpace(s)!="" && len(s)<=n }
func token(s string) bool {
 if !present(s,128) {return false}
 for _,r:=range s {
  if !(r>='a'&&r<='z'||r>='A'&&r<='Z'||r>='0'&&r<='9'||r=='-'||r=='_'||r=='.'||r==':') {return false}
 }
 return true
}
func copyRefs(r []WitnessRef) []WitnessRef {return append([]WitnessRef{},r...)}
func validCandidate(c Candidate) bool {
 if !token(c.ID)||!token(c.Kind)||!present(c.Text,4096)||c.Day<0||c.Day>MaxDay||c.EvidenceClass!="SYNTHETIC"||len(c.Witnesses)<1||len(c.Witnesses)>MaxRefs {return false}
 seen:=map[WitnessRef]bool{}
 for _,w:=range c.Witnesses{
  if !present(w.Source,512)||w.Day<0||w.Day>c.Day||w.Index<0||w.Index>MaxDay||seen[w]{return false}
  seen[w]=true
 }
 return true
}

// Run computes transparent +2 priority/-2 avoid/0 neutral scores, then
// applies only supplied ordered decisions. A score never auto-accepts.
// EDIT leaves an item pending, increments revision and labels wording as
// unverified operator wording. ACCEPT and REJECT are terminal. Replaying a
// complete Input reconstructs the result; nothing is persisted implicitly.
// Errors return zero Result (no partial acceptance or applied revision).
func Run(in Input) (Result,error) {
 if in.ReviewMode!=SyntheticMode&&in.ReviewMode!=CallerMode{return Result{},fmt.Errorf("invalid review mode")}
 if len(in.Candidates)<1||len(in.Candidates)>MaxCandidates||len(in.Decisions)>MaxDecisions{return Result{},fmt.Errorf("input bounds exceeded")}
 if !present(in.Preferences.Origin,512)||len(in.Preferences.PriorityKinds)>MaxKinds||len(in.Preferences.AvoidKinds)>MaxKinds{return Result{},fmt.Errorf("invalid preference origin or bounds")}
 known:=make(map[string]bool,len(in.Candidates))
 for _,c:=range in.Candidates{known[c.Kind]=true}
 score:=map[string]int{}
 for _,k:=range in.Preferences.PriorityKinds{
  if !known[k]||!token(k)||score[k]!=0{return Result{},fmt.Errorf("invalid or duplicate priority kind")}
  score[k]=2
 }
 for _,k:=range in.Preferences.AvoidKinds{
  if !known[k]||!token(k)||score[k]!=0{return Result{},fmt.Errorf("invalid, contradictory or duplicate avoid kind")}
  score[k]=-2
 }
 items:=map[string]ReviewItem{}
 for _,c:=range in.Candidates{
  if !validCandidate(c){return Result{},fmt.Errorf("invalid synthetic candidate or witness")}
  if _,ok:=items[c.ID];ok{return Result{},fmt.Errorf("duplicate candidate ID")}
  c.Witnesses=copyRefs(c.Witnesses)
  items[c.ID]=ReviewItem{Candidate:c,Score:score[c.Kind],Status:Pending,Wording:c.Text,WordingClass:"CALLER_CANDIDATE_WORDING_UNVERIFIED"}
 }
 out:=Result{ReviewMode:in.ReviewMode,Preferences:Preferences{Origin:in.Preferences.Origin,PriorityKinds:append([]string{},in.Preferences.PriorityKinds...),AvoidKinds:append([]string{},in.Preferences.AvoidKinds...)},Pending:[]ReviewItem{},Accepted:[]ReviewItem{},Rejected:[]ReviewItem{},Revisions:[]Revision{},Limitation:"All candidate events are synthetic. Caller source references, operator identity and wording are not authenticated or semantically validated. Acceptance is an explicit narrative selection, not evidence of factual accuracy or scientific validity. Preferences are explicitly supplied, not inferred or learned."}
 for i,d:=range in.Decisions{
  if d.Sequence!=i+1||!token(d.CandidateID)||!present(d.Actor,256)||!present(d.Reason,1024){return Result{},fmt.Errorf("invalid decision sequence or provenance at %d",i+1)}
  item,ok:=items[d.CandidateID]
  if !ok||item.Status!=Pending||d.ExpectedRevision!=item.Revision||d.ExpectedText!=item.Wording{return Result{},fmt.Errorf("unknown candidate, stale or terminal decision at %d",i+1)}
  before:=item
  switch d.Action{
  case "EDIT":
   if !present(d.EditedText,4096)||d.EditedText==item.Wording{return Result{},fmt.Errorf("invalid edit at %d",i+1)}
   item.Wording=d.EditedText
   item.WordingClass="UNVERIFIED_OPERATOR_WORDING"
  case "ACCEPT":
   if d.EditedText!=""{return Result{},fmt.Errorf("accept cannot include edit at %d",i+1)}
   item.Status=Accepted
  case "REJECT":
   if d.EditedText!=""{return Result{},fmt.Errorf("reject cannot include edit at %d",i+1)}
   item.Status=Rejected
  default:return Result{},fmt.Errorf("unsupported decision action at %d",i+1)
  }
  item.Revision++
  out.Revisions=append(out.Revisions,Revision{Decision:d,BeforeStatus:before.Status,AfterStatus:item.Status,BeforeText:before.Wording,AfterText:item.Wording,ResultRevision:item.Revision,Witnesses:copyRefs(item.Candidate.Witnesses)})
  items[d.CandidateID]=item
 }
 for _,x:=range items{
  switch x.Status{case Pending:out.Pending=append(out.Pending,x);case Accepted:out.Accepted=append(out.Accepted,x);case Rejected:out.Rejected=append(out.Rejected,x)}
 }
 rank:=func(items []ReviewItem){
  sort.Slice(items,func(i,j int)bool{
   a,b:=items[i],items[j]
   if a.Score!=b.Score{return a.Score>b.Score}
   if a.Candidate.Day!=b.Candidate.Day{return a.Candidate.Day<b.Candidate.Day}
   return a.Candidate.ID<b.Candidate.ID
  })
 }
 rank(out.Pending);rank(out.Accepted);rank(out.Rejected)
 return out,nil
}
