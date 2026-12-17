package apksig

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

func injectV3Block(apk []byte, signedData []byte) ([]byte, error) {
	eocdOff, eocd, err := findEOCD(apk)
	if err != nil {
		return nil, err
	}
	cdOff := int(binary.LittleEndian.Uint32(eocd[16:]))
	if cdOff < 0 || cdOff > eocdOff {
		return nil, fmt.Errorf("v3: bad CD offset %d", cdOff)
	}
	block := buildSigningBlock([]signingBlockPair{{ID: v3ID, Value: signedData}})
	var out bytes.Buffer
	out.Write(apk[:cdOff])
	out.Write(block)
	out.Write(apk[cdOff:eocdOff])
	newEOCD := append([]byte(nil), eocd...)
	binary.LittleEndian.PutUint32(newEOCD[16:], uint32(cdOff+len(block)))
	out.Write(newEOCD)
	return out.Bytes(), nil
}
