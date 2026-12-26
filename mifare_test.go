package main

import (
 "bytes"
 "errors"
 "reflect"
 "strings"
 "testing"
)
type fakePCSC struct { commands [][]byte; responses [][]byte; readers []string; fail bool }
func(f *fakePCSC)ListReaders()([]string,error){return f.readers,nil}
func(f *fakePCSC)Connect(string)error{return nil}
func(f *fakePCSC)Transmit(cmd []byte)([]byte,error){
 f.commands=append(f.commands,append([]byte(nil),cmd...))
 if f.fail{return nil,errors.New("removed")}
 if len(f.responses)==0{return []byte{0x90,0},nil}
 result:=f.responses[0];f.responses=f.responses[1:];return result,nil
}
func(f *fakePCSC)Disconnect()error{return nil}
func(f *fakePCSC)Close()error{return nil}
func TestClassicAPDUs(t *testing.T){
 f:=&fakePCSC{readers:[]string{"CIR315"},responses:[][]byte{{0x90,0},{0x90,0},{0x12,0x34,0x90,0}}}
 s:=&Session{Device:f,AuthenticatedSector:-1}
 if err:=s.ConnectReader("CIR315");err!=nil{t.Fatal(err)}
 if err:=s.ConnectCard(CardClassic);err!=nil{t.Fatal(err)}
 if err:=s.Auth(4,0x60,0,[]byte{1,2,3,4,5,6});err!=nil{t.Fatal(err)}
 data,err:=s.Read(4,16);if err!=nil{t.Fatal(err)}
 if !reflect.DeepEqual(data,[]byte{0x12,0x34}){t.Fatalf("read=%x",data)}
 want:=[][]byte{{0xFF,0x82,0,0,6,1,2,3,4,5,6},{0xFF,0x86,0,0,5,1,0,4,0x60,0},{0xFF,0xB0,0,4,16}}
 if !reflect.DeepEqual(f.commands,want){t.Fatalf("got %x want %x",f.commands,want)}
 if _,err:=s.Read(8,16);err==nil{t.Fatal("cross-sector read without auth accepted")}
}
func TestWriteProtection(t *testing.T){
 f:=&fakePCSC{readers:[]string{"CIR315"}}
 s:=&Session{Device:f,AuthenticatedSector:-1}
 _=s.ConnectReader("CIR315");_=s.ConnectCard(CardUltralight)
 if err:=s.Write(3,[]byte{1,2,3,4});err==nil{t.Fatal("protected page allowed")}
 if err:=s.Write(4,[]byte{1,2,3});err==nil{t.Fatal("wrong length accepted")}
 if err:=s.Write(4,[]byte{1,2,3,4});err!=nil{t.Fatal(err)}
 if !reflect.DeepEqual(f.commands[0],[]byte{0xFF,0xD6,0,4,4,1,2,3,4}){t.Fatal(f.commands)}
 for _,b:=range []byte{0,3,7,127,143,255}{if b!=0&&!isClassicTrailer(b){t.Fatalf("missed sector trailer %d",b)}}
}
func TestErrors(t *testing.T){
 f:=&fakePCSC{responses:[][]byte{{0x63,0}}}
 s:=&Session{Device:f,CardConnected:true,Type:CardUltralight}
 if _,err:=s.UID();err==nil||!strings.Contains(err.Error(),"6300"){t.Fatal(err)}
 f.fail=true
 s.CardConnected=true
 if _,err:=s.UID();err==nil||s.CardConnected{t.Fatal("connection not invalidated")}
 if _,err:=parseBlock("256");err==nil{t.Fatal("overflow allowed")}
 if _,err:=parseHexBytes("abc");err==nil{t.Fatal("odd hex allowed")}
}
func TestInteractiveCLI(t *testing.T){
 f:=&fakePCSC{readers:[]string{"CIR315 A"}}
 s:=&Session{Device:f,AuthenticatedSector:-1}
 var output,errors bytes.Buffer
 code:=run(s,nil,strings.NewReader("list\nconnectReader \"CIR315 A\"\nconnectCard ultralight\ncardUID\nexit\n"),&output,&errors)
 if code!=0||errors.Len()>0||!strings.Contains(output.String(),"CIR315 A"){t.Fatalf("code=%d output=%s errors=%s",code,output.String(),errors.String())}
}

func TestUltralightLengths(t *testing.T){
 for _,size:=range []byte{4,8,12,16}{
  f:=&fakePCSC{}
  s:=&Session{Device:f,CardConnected:true,Type:CardUltralight}
  if _,err:=s.Read(4,size);err!=nil{t.Fatal(err)}
  if !bytes.Equal(f.commands[0],[]byte{0xFF,0xB0,0,4,size}){t.Fatalf("read command=%x",f.commands)}
 }
 for _,size:=range []int{4,16}{
  f:=&fakePCSC{}
  s:=&Session{Device:f,CardConnected:true,Type:CardUltralight}
  data:=make([]byte,size)
  for i:=range data{data[i]=byte(i)}
  if err:=s.Write(4,data);err!=nil{t.Fatal(err)}
  want:=append([]byte{0xFF,0xD6,0,4,byte(size)},data...)
  if len(f.commands)!=1||!bytes.Equal(f.commands[0],want){t.Fatalf("write command=%x, want %x",f.commands,want)}
 }
}
func TestInvalidLengths(t *testing.T){
 f:=&fakePCSC{}
 s:=&Session{Device:f,CardConnected:true,Type:CardUltralight}
 for _,size:=range []byte{0,1,5,20,255}{
  if _,err:=s.Read(4,size);err==nil{t.Fatalf("invalid read size accepted: %d",size)}
 }
 for _,size:=range []int{0,3,8,12,17,272}{
  if err:=s.Write(4,make([]byte,size));err==nil{t.Fatalf("invalid write size accepted: %d",size)}
 }
 if err:=s.Write(3,make([]byte,16));err==nil{t.Fatal("protected page accepted for 16-byte write")}
 s.Type=CardClassic;s.AuthenticatedSector=1
 if _,err:=s.Read(4,4);err==nil{t.Fatal("Classic accepted short read")}
 if err:=s.Write(4,make([]byte,4));err==nil{t.Fatal("Classic accepted short write")}
 if len(f.commands)!=0{t.Fatalf("unexpected APDUs: %x",f.commands)}
}
func TestCLIReadLength(t *testing.T){
 f:=&fakePCSC{}
 s:=&Session{Device:f,CardConnected:true,Type:CardUltralight}
 var out bytes.Buffer
 for _,args:=range [][]string{{"cardRead","4"},{"cardRead","4","16"},{"cardRead","4","0x08"}}{
  if err:=execute(s,args,&out);err!=nil{t.Fatal(err)}
 }
 want:=[][]byte{{0xFF,0xB0,0,4,4},{0xFF,0xB0,0,4,16},{0xFF,0xB0,0,4,8}}
 if !reflect.DeepEqual(f.commands,want){t.Fatalf("got %x, want %x",f.commands,want)}
 for _,size:=range []string{"0","256","abc"}{
  if err:=execute(s,[]string{"cardRead","4",size},&out);err==nil{t.Fatalf("invalid length accepted: %s",size)}
 }
 if len(f.commands)!=3{t.Fatal("unexpected APDU for invalid length")}
}
