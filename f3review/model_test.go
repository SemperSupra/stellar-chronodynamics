package f3review

import (
 "encoding/json"
 "os"
 "reflect"
 "testing"
 "strings"
)
func fixture(t *testing.T) Input {
 t.Helper()
 b,e:=os.ReadFile("fixtures/operator-synthetic.json");if e!=nil{t.Fatal(e)}
 var in Input
 if e=json.Unmarshal(b,&in);e!=nil{t.Fatal(e)}
 return in
}
func TestScriptedRevisionAndReplay(t *testing.T){
 in:=fixture(t);before,_:=json.Marshal(in)
 a,e:=Run(in);if e!=nil{t.Fatal(e)}
 b,e:=Run(in);if e!=nil||!reflect.DeepEqual(a,b){t.Fatalf("replay mismatch %v",e)}
 after,_:=json.Marshal(in);if string(before)!=string(after){t.Fatal("input mutation")}
 if len(a.Accepted)!=1||len(a.Rejected)!=1||len(a.Pending)!=2||len(a.Revisions)!=3{t.Fatal("incorrect custody")}
 x:=a.Accepted[0]
 if x.Candidate.ID!="departure-11"||x.Candidate.Text!=in.Candidates[1].Text||x.Wording!=in.Decisions[0].EditedText||x.WordingClass!="UNVERIFIED_OPERATOR_WORDING"||x.Revision!=2||x.Score!=2 {t.Fatalf("unexpected accepted %+v",x)}
 if a.Pending[0].Candidate.ID!="arrival-13"||a.Pending[1].Candidate.ID!="repair-10"||a.Rejected[0].Score!=-2{t.Fatal("wrong explicit ranking")}
 for i,r:=range a.Revisions{
  if r.Decision.Sequence!=i+1||len(r.Witnesses)!=1||r.Witnesses[0].Source!="synthetic-fixture:disrupted" {t.Fatal("missing audit witnesses")}
 }
 if a.Revisions[0].BeforeText!=x.Candidate.Text||a.Revisions[0].AfterStatus!=Pending||a.Revisions[1].AfterStatus!=Accepted||a.Revisions[2].AfterStatus!=Rejected{t.Fatal("audit transitions incorrect")}
}
func TestPreferenceDoesNotApproveAndTieBreak(t *testing.T){
 in:=fixture(t);in.Decisions=nil
 in.Candidates[0].Kind="migration"
 a,e:=Run(in);if e!=nil{t.Fatal(e)}
 if len(a.Pending)!=4||len(a.Accepted)!=0||len(a.Rejected)!=0||len(a.Revisions)!=0{t.Fatal("ranking approved/rejected automatically")}
 for i,id:=range []string{"repair-10","departure-11","arrival-13","split-14"} {if a.Pending[i].Candidate.ID!=id{t.Fatal("ranking mismatch")}}
 // Same day and score ties use stable IDs, not input ordering.
 in.Candidates[0].ID="z";in.Candidates[1].ID="a";in.Candidates[1].Day=10;in.Candidates[1].Witnesses[0].Day=10
 a,e=Run(in);if e!=nil||a.Pending[0].Candidate.ID!="a"{t.Fatal("stable ID tie breaker")}
}
func TestExplicitRefusalsAtomic(t *testing.T){
 tests:=map[string]func(*Input){
  "absent priority":func(x *Input){x.Preferences.PriorityKinds=[]string{"NOT_IN_QUEUE"}},
  "absent avoid":func(x *Input){x.Preferences.AvoidKinds=[]string{"NOT_IN_QUEUE"}},
  "oversized Thai label":func(x *Input){x.Decisions[0].Actor=strings.Repeat("ก",86)},
  "oversized Thai reason":func(x *Input){x.Decisions[0].Reason=strings.Repeat("ก",342)},
  "oversized Thai wording":func(x *Input){x.Decisions[0].EditedText=strings.Repeat("ก",1366)},
  "invalid mode":func(x *Input){x.ReviewMode="AUTHENTICATED"},
  "duplicate candidate":func(x *Input){x.Candidates[1].ID=x.Candidates[0].ID},
  "non-synthetic candidate":func(x *Input){x.Candidates[0].EvidenceClass="OBSERVED"},
  "no witness":func(x *Input){x.Candidates[0].Witnesses=nil},
  "future witness":func(x *Input){x.Candidates[0].Witnesses[0].Day=11},
  "negative witness":func(x *Input){x.Candidates[0].Witnesses[0].Index=-1},
  "duplicate witness":func(x *Input){x.Candidates[0].Witnesses=append(x.Candidates[0].Witnesses,x.Candidates[0].Witnesses[0])},
  "conflicting preference":func(x *Input){x.Preferences.AvoidKinds=append(x.Preferences.AvoidKinds,"migration")},
  "duplicate preference":func(x *Input){x.Preferences.PriorityKinds=append(x.Preferences.PriorityKinds,"migration")},
  "missing preference origin":func(x *Input){x.Preferences.Origin=""},
  "bad sequence":func(x *Input){x.Decisions[1].Sequence=3},
  "missing actor":func(x *Input){x.Decisions[1].Actor=""},
  "missing reason":func(x *Input){x.Decisions[1].Reason=""},
  "stale text":func(x *Input){x.Decisions[1].ExpectedText=x.Decisions[0].ExpectedText},
  "stale revision":func(x *Input){x.Decisions[1].ExpectedRevision=0},
  "unknown candidate":func(x *Input){x.Decisions[1].CandidateID="unknown"},
  "contradict terminal":func(x *Input){x.Decisions[2]=Decision{Sequence:3,CandidateID:"departure-11",Action:"REJECT",ExpectedRevision:2,ExpectedText:x.Decisions[0].EditedText,Actor:"synthetic-operator",Reason:"contradiction"}},
  "accept with text edit":func(x *Input){x.Decisions[1].EditedText="other"},
  "blank edit":func(x *Input){x.Decisions[0].EditedText=" "},
  "unchanged edit":func(x *Input){x.Decisions[0].EditedText=x.Decisions[0].ExpectedText},
  "unknown action":func(x *Input){x.Decisions[0].Action="REOPEN"},
 }
 for n,change:=range tests{t.Run(n,func(t *testing.T){
  in:=fixture(t);change(&in)
  got,e:=Run(in);if e==nil||!reflect.DeepEqual(got,Result{}){t.Fatalf("did not reject atomically: %+v %v",got,e)}
 })}
}
func TestCallerSuppliedRemainsUnverified(t *testing.T){
 in:=fixture(t);in.ReviewMode=CallerMode
 a,e:=Run(in);if e!=nil||a.ReviewMode!=CallerMode||a.Accepted[0].WordingClass!="UNVERIFIED_OPERATOR_WORDING"||a.Limitation==""{t.Fatal("lost verification boundary")}
}

func TestExactByteLimitsPreserveWhitespace(t *testing.T) {
	in := fixture(t)
	d := &in.Decisions[0]
	d.Actor = strings.Repeat("a", 256)
	d.Reason = " " + strings.Repeat("ก", 341)
	d.EditedText = strings.Repeat("ก", 1365) + " "
	in.Decisions[1].ExpectedText = d.EditedText
	got, err := Run(in)
	if err != nil || !reflect.DeepEqual(got.Revisions[0].Decision, *d) {
		t.Fatalf("boundary text changed or refused: %v", err)
	}
}
