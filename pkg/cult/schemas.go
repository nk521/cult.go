package cult

import "encoding/json"

type SendOtpReq struct {
	Phone              string                `json:"phone"`
	Medium             string                `json:"medium"`
	CountryCallingCode string                `json:"countryCallingCode"`
	DeviceInfo         SendOtpReq_DeviceInfo `json:"deviceInfo"`
}

type SendOtpConfirmReq struct {
	Phone              string                `json:"phone"`
	Otp                string                `json:"otp"`
	CountryCallingCode string                `json:"countryCallingCode"`
	CaptchaResponse    *string               `json:"captchaResponse"`
	DeviceInfo         SendOtpReq_DeviceInfo `json:"deviceInfo"`
}

type SendOtpReq_DeviceInfo struct {
	AppID             string `json:"appId"`
	BundleID          string `json:"bundleId"`
	DeviceID          string `json:"deviceId"`
	OsName            string `json:"osName"`
	Brand             string `json:"brand"`
	Model             string `json:"model"`
	OsVersion         string `json:"osVersion"`
	EncryptedDeviceID string `json:"encryptedDeviceId"`
}

type SendOtpConfirmResp struct {
	Session Session `json:"session"`
}

type Session struct {
	At          string       `json:"at"`
	St          string       `json:"st"`
	Gate        Session_Gate `json:"gate"`
	DeviceID    string       `json:"deviceId"`
	TlaSemusnoc string       `json:"tlaSemusnoc"`
}
type Session_Gate struct {
	Type string `json:"type"`
}

type UniversalQrResp struct {
	Widgets []struct {
		WidgetType string          `json:"widgetType"`
		Data       json.RawMessage `json:"data"`
	} `json:"widgets"`
}

type UniversalQRWidgetData struct {
	QRCodeInfo struct {
		QRCodeString    string `json:"qrCodeString"`
		RefreshURL      string `json:"refreshUrl"`
		RefreshInterval int    `json:"refreshInterval"`
	} `json:"qrCodeInfo"`
}

type RefreshQRResp struct {
	QRString          string `json:"qrString"`
	ValidityTimInSecs int    `json:"validityTimInSecs"`
}
