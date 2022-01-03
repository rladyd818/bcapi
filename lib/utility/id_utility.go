package utility

import (
	"bytes"
)

// MakeBizID :
func MakeBizID(pHeaderID string, pLastIDLength int) string {
	var returnID string = ""
	var byteBuff bytes.Buffer
	byteBuff.WriteString(pHeaderID)
	byteBuff.WriteString(GetCurTime("20060102150405"))
	byteBuff.WriteString(MakeStrRandom(pLastIDLength))
	returnID = byteBuff.String()
	byteBuff.Reset()
	return returnID
}

// MakeBizNumber :
func MakeBizNumber(pHeaderID string, pLastIDLength int) string {
	var returnID string = ""
	var byteBuff bytes.Buffer
	byteBuff.WriteString(pHeaderID)
	byteBuff.WriteString(GetCurTime("20060102150405"))
	byteBuff.WriteString(MakeNumRandom(pLastIDLength))
	returnID = byteBuff.String()
	byteBuff.Reset()
	return returnID
}

// MakeBizYymmddNumber :
func MakeBizYymmddNumber(pHeaderID string, pLastIDLength int) string {
	var returnID string = ""
	var byteBuff bytes.Buffer
	byteBuff.WriteString(pHeaderID)
	byteBuff.WriteString(GetCurTime("20060102"))
	byteBuff.WriteString(MakeNumRandom(pLastIDLength))
	returnID = byteBuff.String()
	byteBuff.Reset()
	return returnID
}
