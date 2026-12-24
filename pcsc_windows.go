//go:build windows

package main

import (
 "errors"
 "fmt"
 "syscall"
 "unsafe"
)
const ( scopeUser=0; shareShared=2; protoT0=1; protoT1=2; leaveCard=0 )
var (
 winscard=syscall.NewLazyDLL("winscard.dll")
 establish=winscard.NewProc("SCardEstablishContext")
 release=winscard.NewProc("SCardReleaseContext")
 listReaders=winscard.NewProc("SCardListReadersW")
 connect=winscard.NewProc("SCardConnectW")
 disconnect=winscard.NewProc("SCardDisconnect")
 transmit=winscard.NewProc("SCardTransmit")
)
type pciRequest struct { Protocol uint32; Length uint32 }
type nativePCSC struct { context uintptr; card uintptr; protocol uint32 }
func check(result uintptr)error { if uint32(result)==0{return nil};return fmt.Errorf("PC/SC status 0x%08X",uint32(result)) }
func newPCSC()(PCSC,error){
 p:=&nativePCSC{}
 ret,_,_:=establish.Call(scopeUser,0,0,uintptr(unsafe.Pointer(&p.context)))
 if err:=check(ret);err!=nil{return nil,fmt.Errorf("establish context: %w",err)}
 return p,nil
}
func(p *nativePCSC)ListReaders()([]string,error){
 var length uint32
 ret,_,_:=listReaders.Call(p.context,0,0,uintptr(unsafe.Pointer(&length)))
 if err:=check(ret);err!=nil{return nil,err}
 if length==0{return nil,nil}
 data:=make([]uint16,length)
 ret,_,_ = listReaders.Call(p.context,0,uintptr(unsafe.Pointer(&data[0])),uintptr(unsafe.Pointer(&length)))
 if err:=check(ret);err!=nil{return nil,err}
 names:=[]string{};start:=0
 for i,v:=range data {
  if v!=0{continue}
  if i==start{break}
  names=append(names,syscall.UTF16ToString(data[start:i]));start=i+1
 }
 return names,nil
}
func(p *nativePCSC)Connect(reader string)error{
 if p.card!=0{return errors.New("card already connected")}
 name,err:=syscall.UTF16PtrFromString(reader);if err!=nil{return err}
 var card uintptr;var protocol uint32
 ret,_,_:=connect.Call(p.context,uintptr(unsafe.Pointer(name)),shareShared,protoT0|protoT1,uintptr(unsafe.Pointer(&card)),uintptr(unsafe.Pointer(&protocol)))
 if err:=check(ret);err!=nil{return fmt.Errorf("connect reader: %w",err)}
 p.card=card;p.protocol=protocol;return nil
}
func(p *nativePCSC)Transmit(apdu []byte)([]byte,error){
 if p.card==0{return nil,errors.New("card not connected")}
 if len(apdu)==0{return nil,errors.New("empty APDU")}
 pci:=pciRequest{p.protocol,uint32(unsafe.Sizeof(pciRequest{}))}
 response:=make([]byte,4096);size:=uint32(len(response))
 ret,_,_:=transmit.Call(p.card,uintptr(unsafe.Pointer(&pci)),uintptr(unsafe.Pointer(&apdu[0])),uintptr(len(apdu)),0,uintptr(unsafe.Pointer(&response[0])),uintptr(unsafe.Pointer(&size)))
 if err:=check(ret);err!=nil{return nil,fmt.Errorf("transmit APDU: %w",err)}
 if size>uint32(len(response)){return nil,errors.New("invalid response length")}
 return response[:size],nil
}
func(p *nativePCSC)Disconnect()error{
 if p.card==0{return nil}
 ret,_,_:=disconnect.Call(p.card,leaveCard)
 p.card=0;p.protocol=0;return check(ret)
}
func(p *nativePCSC)Close()error{
 err:=p.Disconnect()
 if p.context!=0 {
  ret,_,_:=release.Call(p.context);p.context=0
  if e:=check(ret);e!=nil{err=errors.Join(err,e)}
 }
 return err
}
