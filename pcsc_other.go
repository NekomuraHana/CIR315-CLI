//go:build !windows

package main
import "errors"
func newPCSC()(PCSC,error){return nil,errors.New("PC/SC transport currently supports Windows only")}
