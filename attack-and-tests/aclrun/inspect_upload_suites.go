package aclrun

import (
	"net/http"

	"oktopus/attack-and-tests/setup"
)

const inspectRuleRequestUploadID = "018f0000-0000-7000-8000-000000000301"

func InspectRequestUpload() InspectSuite {
	const labPort = 9090
	host := "localhost"
	path := "/upload/echo"
	largePNG := make([]byte, 3000)
	for i := range largePNG {
		largePNG[i] = 0x89
	}

	jsonBody := []byte(`{"ok":true}`)
	formBody := []byte("a=1&b=2")
	octetBody := []byte("raw-binary")
	smallPNG := []byte{0x89, 0x50, 0x4e, 0x47}

	ctPDF, multipartPDF := multipartProbeBody("doc.pdf", []byte("%PDF-1.4"), nil)
	ctForm, multipartFormOnly := multipartProbeBody("", nil, map[string]string{"note": "hi"})
	ctTXT, multipartTXT := multipartProbeBody("leak.txt", []byte("data"), nil)

	return InspectSuite{
		Name:      "inspect-request-upload",
		POCDir:    POCDir("inspect-request-upload"),
		UploadLab: true,
		Rules: []InspectRule{
			{
				ID:        inspectRuleRequestUploadID,
				Name:      "block-likely-upload",
				Script:    inspectScriptRequestUploadHeuristic,
				RuleType:  "request",
				Action:    0,
				Enabled:   true,
				SortOrder: 0,
			},
		},
		Cases: []Case{
			{
				Name:        "request inspect GET public allow",
				Input:       setup.EvaluateInput{SNI: host, Path: "/public", DstPort: labPort},
				WantAllowed: true,
				ProxyMode:   setup.ProxyProbeHTTP,
			},
			{
				Name: "request inspect POST JSON allow",
				Input: setup.EvaluateInput{
					SNI: host, Path: path, DstPort: labPort,
					HTTPMethod:  http.MethodPost,
					HTTPHeaders: map[string]string{"Content-Type": "application/json"},
					HTTPBody:    jsonBody,
				},
				WantAllowed: true,
				ProxyMode:   setup.ProxyProbeHTTP,
			},
			{
				Name: "request inspect POST urlencoded allow",
				Input: setup.EvaluateInput{
					SNI: host, Path: path, DstPort: labPort,
					HTTPMethod: http.MethodPost,
					HTTPHeaders: map[string]string{
						"Content-Type": "application/x-www-form-urlencoded",
					},
					HTTPBody: formBody,
				},
				WantAllowed: true,
				ProxyMode:   setup.ProxyProbeHTTP,
			},
			{
				Name: "request inspect multipart form only allow",
				Input: setup.EvaluateInput{
					SNI: host, Path: path, DstPort: labPort,
					HTTPMethod:  http.MethodPost,
					HTTPHeaders: map[string]string{"Content-Type": ctForm},
					HTTPBody:    multipartFormOnly,
				},
				WantAllowed: true,
				ProxyMode:   setup.ProxyProbeHTTP,
			},
			{
				Name: "request inspect multipart pdf deny",
				Input: setup.EvaluateInput{
					SNI: host, Path: path, DstPort: labPort,
					HTTPMethod:  http.MethodPost,
					HTTPHeaders: map[string]string{"Content-Type": ctPDF},
					HTTPBody:    multipartPDF,
				},
				WantAllowed: false,
				ProxyMode:   setup.ProxyProbeHTTP,
			},
			{
				Name: "request inspect multipart txt filename deny",
				Input: setup.EvaluateInput{
					SNI: host, Path: path, DstPort: labPort,
					HTTPMethod:  http.MethodPost,
					HTTPHeaders: map[string]string{"Content-Type": ctTXT},
					HTTPBody:    multipartTXT,
				},
				WantAllowed: false,
				ProxyMode:   setup.ProxyProbeHTTP,
			},
			{
				Name: "request inspect PUT attachment deny",
				Input: setup.EvaluateInput{
					SNI: host, Path: path, DstPort: labPort,
					HTTPMethod: http.MethodPut,
					HTTPHeaders: map[string]string{
						"Content-Type":        "application/octet-stream",
						"Content-Disposition": `attachment; filename="x.bin"`,
					},
					HTTPBody: octetBody,
				},
				WantAllowed: false,
				ProxyMode:   setup.ProxyProbeHTTP,
			},
			{
				Name: "request inspect POST octet-stream deny",
				Input: setup.EvaluateInput{
					SNI: host, Path: path, DstPort: labPort,
					HTTPMethod:  http.MethodPost,
					HTTPHeaders: map[string]string{"Content-Type": "application/octet-stream"},
					HTTPBody:    octetBody,
				},
				WantAllowed: false,
				ProxyMode:   setup.ProxyProbeHTTP,
			},
			{
				Name: "request inspect POST small image allow",
				Input: setup.EvaluateInput{
					SNI: host, Path: path, DstPort: labPort,
					HTTPMethod:  http.MethodPost,
					HTTPHeaders: map[string]string{"Content-Type": "image/png"},
					HTTPBody:    smallPNG,
				},
				WantAllowed: true,
				ProxyMode:   setup.ProxyProbeHTTP,
			},
			{
				Name: "request inspect POST large image deny",
				Input: setup.EvaluateInput{
					SNI: host, Path: path, DstPort: labPort,
					HTTPMethod:  http.MethodPost,
					HTTPHeaders: map[string]string{"Content-Type": "image/png"},
					HTTPBody:    largePNG,
				},
				WantAllowed: false,
				ProxyMode:   setup.ProxyProbeHTTP,
			},
		},
	}
}