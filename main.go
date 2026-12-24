package main

import (
 "bufio"
 "encoding/hex"
 "fmt"
 "io"
 "os"
 "strings"
)
func execute(s *Session,args []string,out io.Writer)error{
 if len(args)==0{return nil}
 switch args[0]{
 case "list":
  if len(args)!=1{return fmt.Errorf("usage: list")}
  names,err:=s.Device.ListReaders();if err!=nil{return err}
  for i,name:=range names{fmt.Fprintf(out,"%d: %s\n",i,name)}
 case "connectReader":
  if len(args)!=2{return fmt.Errorf("usage: connectReader <exact reader name>")}
  return s.ConnectReader(args[1])
 case "connectCard":
  if len(args)!=2{return fmt.Errorf("usage: connectCard <classic|ultralight>")}
  return s.ConnectCard(CardType(strings.ToLower(args[1])))
 case "disconnectCard":
  if len(args)!=1{return fmt.Errorf("usage: disconnectCard")}
  return s.DisconnectCard()
 case "cardUID":
  if len(args)!=1{return fmt.Errorf("usage: cardUID")}
  data,err:=s.UID();if err!=nil{return err}
  fmt.Fprintln(out,strings.ToUpper(hex.EncodeToString(data)))
 case "cardAuth":
  if len(args)!=5{return fmt.Errorf("usage: cardAuth <block> <A|B> <slot> <12-hex-digit-key>")}
  block,err:=parseBlock(args[1]);if err!=nil{return err}
  keyType:=byte(0x60)
  if strings.EqualFold(args[2],"B"){keyType=0x61}else if !strings.EqualFold(args[2],"A"){return fmt.Errorf("key type must be A or B")}
  slot,err:=parseBlock(args[3]);if err!=nil{return err}
  key,err:=parseHexBytes(args[4]);if err!=nil{return err}
  return s.Auth(block,keyType,slot,key)
 case "cardRead":
  if len(args)!=2&&len(args)!=3{return fmt.Errorf("usage: cardRead <block-or-page> [length]")}
  block,err:=parseBlock(args[1]);if err!=nil{return err}
  size:=byte(16)
  if s.Type==CardUltralight{size=4}
  if len(args)==3{
   size,err=parseBlock(args[2]);if err!=nil{return err}
  }
  data,err:=s.Read(block,size);if err!=nil{return err}
  fmt.Fprintln(out,strings.ToUpper(hex.EncodeToString(data)))
 case "cardWrite":
  if len(args)!=3{return fmt.Errorf("usage: cardWrite <block-or-page> <hex-data>")}
  block,err:=parseBlock(args[1]);if err!=nil{return err}
  data,err:=parseHexBytes(args[2]);if err!=nil{return err}
  return s.Write(block,data)
 case "help":
  fmt.Fprintln(out,"list | connectReader <name> | connectCard <classic|ultralight> | disconnectCard | cardUID | cardAuth <block> <A|B> <slot> <key-hex> | cardRead <block/page> [length] | cardWrite <block/page> <hex-data> | exit")
 default:
  return fmt.Errorf("unknown command %q; type help",args[0])
 }
 return nil
}
func splitArgs(line string)([]string,error){
 var result []string;var part strings.Builder;quoted:=false;active:=false
 for _,ch:=range line {
  switch {
  case ch=='"':quoted=!quoted;active=true
  case (ch==' '||ch=='\t')&&!quoted:
   if active{result=append(result,part.String());part.Reset();active=false}
  default:part.WriteRune(ch);active=true
  }
 }
 if quoted{return nil,fmt.Errorf("unterminated quote")}
 if active{result=append(result,part.String())}
 return result,nil
}
func run(s *Session,args []string,input io.Reader,out,errout io.Writer)int{
 if len(args)>0 {
  if err:=execute(s,args,out);err!=nil{fmt.Fprintln(errout,"error:",err);return 1}
  return 0
 }
 scanner:=bufio.NewScanner(input)
 fmt.Fprintln(out,"CIR315 CLI (type help or exit)")
 for {
  fmt.Fprint(out,"cir315tools> ")
  if !scanner.Scan(){break}
  line:=strings.TrimSpace(scanner.Text())
  if line==""{continue}
  if line=="exit"||line=="quit"{break}
  args,err:=splitArgs(line)
  if err!=nil{fmt.Fprintln(errout,"error:",err);continue}
  if err:=execute(s,args,out);err!=nil{fmt.Fprintln(errout,"error:",err)}
 }
 if err:=scanner.Err();err!=nil{fmt.Fprintln(errout,"error:",err);return 1}
 return 0
}
func main(){
 device,err:=newPCSC()
 if err!=nil{fmt.Fprintln(os.Stderr,"error:",err);os.Exit(1)}
 status:=run(&Session{Device:device,Type:CardUnknown,AuthenticatedSector:-1},os.Args[1:],os.Stdin,os.Stdout,os.Stderr)
 if err:=device.Close();err!=nil{fmt.Fprintln(os.Stderr,"error closing PC/SC:",err);status=1}
 os.Exit(status)
}
