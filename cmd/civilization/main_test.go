package main
import("bytes";"os";"path/filepath";"testing")
func TestRefusals(t *testing.T){
 for _,s:=range []string{"null","{} {}","{\"unknown\":1}", ""}{
  p:=filepath.Join(t.TempDir(),"input.json");if err:=os.WriteFile(p,[]byte(s),0600);err!=nil{t.Fatal(err)}
  if err:=run([]string{"-input",p},new(bytes.Buffer));err==nil{t.Fatalf("accepted %q",s)}
 }
 if run(nil,new(bytes.Buffer))==nil || run([]string{"-input","x","extra"},new(bytes.Buffer))==nil{t.Fatal("accepted invalid arguments")}
}
