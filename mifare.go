package main

import (
 "encoding/hex"
 "errors"
 "fmt"
 "strconv"
 "strings"
)
type CardType string
const ( CardUnknown CardType="unknown"; CardClassic CardType="classic"; CardUltralight CardType="ultralight" )
type PCSC interface {
 ListReaders()([]string,error)
 Connect(string)error
 Transmit([]byte)([]byte,error)
 Disconnect()error
 Close()error
}
type Session struct {
 Device PCSC
 Reader string
 CardConnected bool
 Type CardType
 AuthenticatedSector int
}
func(s *Session)ConnectReader(name string)error{
 readers,err:=s.Device.ListReaders();if err!=nil{return err}
 for _,reader:=range readers {
  if reader==name {
   if s.CardConnected{if err:=s.DisconnectCard();err!=nil{return err}}
   s.Reader=name;return nil
  }
 }
 return fmt.Errorf("reader %q not found",name)
}
func(s *Session)ConnectCard(kind CardType)error{
 if s.Reader==""{return errors.New("run connectReader first")}
 if kind!=CardClassic&&kind!=CardUltralight{return errors.New("card type must be classic or ultralight")}
 if s.CardConnected{if err:=s.DisconnectCard();err!=nil{return err}}
 if err:=s.Device.Connect(s.Reader);err!=nil{return err}
 s.CardConnected=true;s.Type=kind;s.AuthenticatedSector=-1;return nil
}
func(s *Session)DisconnectCard()error{
 err:=s.Device.Disconnect()
 s.CardConnected=false;s.Type=CardUnknown;s.AuthenticatedSector=-1
 return err
}
func(s *Session)send(apdu []byte)([]byte,error){
 if !s.CardConnected{return nil,errors.New("card not connected")}
 response,err:=s.Device.Transmit(apdu)
 if err!=nil{
  _=s.DisconnectCard()
  return nil,err
 }
 if len(response)<2{return nil,errors.New("APDU missing status words")}
 sw:=uint16(response[len(response)-2])<<8|uint16(response[len(response)-1])
 if sw!=0x9000{return nil,fmt.Errorf("APDU status %04X",sw)}
 return response[:len(response)-2],nil
}
func(s *Session)UID()([]byte,error){return s.send([]byte{0xFF,0xCA,0,0,0})}
func classicSector(block byte)int{
 if block<128{return int(block)/4}
 return 32+int(block-128)/16
}
func isClassicTrailer(block byte)bool{
 if block<128{return block%4==3}
 return block%16==15
}
func(s *Session)Auth(block,keyType,slot byte,key []byte)error{
 if s.Type!=CardClassic{return errors.New("cardAuth requires MIFARE Classic")}
 if keyType!=0x60&&keyType!=0x61{return errors.New("key type must be A or B")}
 if slot>1{return errors.New("key slot must be 0 or 1")}
 if len(key)!=6{return errors.New("key must be six bytes")}
 s.AuthenticatedSector=-1
 load:=append([]byte{0xFF,0x82,0,slot,6},key...)
 if _,err:=s.send(load);err!=nil{return fmt.Errorf("load key: %w",err)}
 if _,err:=s.send([]byte{0xFF,0x86,0,0,5,1,0,block,keyType,slot});err!=nil{return fmt.Errorf("authenticate: %w",err)}
 s.AuthenticatedSector=classicSector(block)
 return nil
}
func(s *Session)Read(block, size byte)([]byte,error){
 switch s.Type{
 case CardClassic:
  if s.AuthenticatedSector!=classicSector(block){return nil,errors.New("run cardAuth for target sector first")}
  if size!=16{return nil,errors.New("Classic read length must be 16 bytes")}
 case CardUltralight:
  if size!=4&&size!=8&&size!=12&&size!=16{return nil,errors.New("Ultralight read length must be 4, 8, 12 or 16 bytes")}
 default:return nil,errors.New("run connectCard first")
 }
 return s.send([]byte{0xFF,0xB0,0,block,size})
}
func(s *Session)Write(block byte,data []byte)error{
 switch s.Type{
 case CardClassic:
  if s.AuthenticatedSector!=classicSector(block){return errors.New("run cardAuth for target sector first")}
  if block==0||isClassicTrailer(block){return errors.New("manufacturer/sector trailer block write blocked")}
  if len(data)!=16{return fmt.Errorf("Classic write length must be 16 bytes, got %d",len(data))}
 case CardUltralight:
  if block<4{return errors.New("Ultralight manufacturer/OTP/lock page write blocked")}
  if len(data)!=4&&len(data)!=16{return fmt.Errorf("Ultralight write length must be 4 or 16 bytes, got %d",len(data))}
 default:return errors.New("run connectCard first")
 }
 // Let the reader choose the RF command based on Lc; do not split 16-byte writes.
 apdu:=append([]byte{0xFF,0xD6,0,block,byte(len(data))},data...)
 _,err:=s.send(apdu);return err
}
func parseBlock(text string)(byte,error){
 value,err:=strconv.ParseUint(text,0,8)
 if err!=nil{return 0,fmt.Errorf("invalid block/page %q (hex uses 0x): %w",text,err)}
 return byte(value),nil
}
func parseHexBytes(text string)([]byte,error){
 value:=strings.ReplaceAll(strings.ReplaceAll(text," ",""),":","")
 result,err:=hex.DecodeString(value)
 if err!=nil{return nil,fmt.Errorf("invalid hex: %w",err)}
 return result,nil
}
