package cult

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

const BaseAddr string = "https://www.cult.fit"

type Cult struct {
	Phone             string
	DeviceId          string
	EncryptedDeviceId string

	Session *Session
}

func NewCult(phone string) *Cult {
	device_id := genRandomDeviceId()

	return &Cult{
		Phone:             phone,
		DeviceId:          device_id,
		EncryptedDeviceId: encryptDeviceId(device_id),
	}
}

func (c *Cult) LoginPreOTP() error {
	// headers := getDefaultHeaders(c)

	body, err := json.Marshal(SendOtpReq{
		Phone:              c.Phone,
		Medium:             "sms",
		CountryCallingCode: "+91",
		DeviceInfo: SendOtpReq_DeviceInfo{
			AppID:             "fit.cure.android",
			BundleID:          "fit.cure.android",
			DeviceID:          c.DeviceId,
			OsName:            "Android",
			Brand:             "Bruv",
			Model:             "cult.go",
			OsVersion:         "",
			EncryptedDeviceID: c.EncryptedDeviceId,
		},
	})

	if err != nil {
		return fmt.Errorf("failed to marshal LoginPreOTP json: %s", err)
	}

	res, err := http.Post(BaseAddr+"/api/auth/loginPhoneSendOtp", "application/json", bytes.NewBuffer(body))

	if err != nil {
		return fmt.Errorf("error with LoginPreOTP request: %s", err)
	}

	if err = raiseErrorCodeNotFound(res, []int{http.StatusOK}); err != nil {
		return err
	}

	var resObj map[string]any
	err = unmarshalResToStruct(res, &resObj)

	if err != nil {
		return err
	}

	if resObj["success"] != true {
		return fmt.Errorf("response object's success key is not true. whole object: %s", resObj)
	}

	return nil
}

func (c *Cult) LoginPostOTP(otp string) error {
	body, err := json.Marshal(SendOtpConfirmReq{
		Phone:              c.Phone,
		Otp:                otp,
		CaptchaResponse:    nil,
		CountryCallingCode: "+91",
		DeviceInfo: SendOtpReq_DeviceInfo{
			AppID:             "fit.cure.android",
			BundleID:          "fit.cure.android",
			DeviceID:          c.DeviceId,
			OsName:            "Android",
			Brand:             "Bruv",
			Model:             "cult.go",
			OsVersion:         "",
			EncryptedDeviceID: c.EncryptedDeviceId,
		},
	})

	if err != nil {
		return fmt.Errorf("failed to marshal LoginPostOTP json: %s", err)
	}

	req, err := http.NewRequest("POST", BaseAddr+"/api/auth/loginPhoneVerifyOtp", bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("error with LoginPostOTP request creation: %s", err)
	}
	req.Header = *getDefaultHeaders(c)

	res, err := http.DefaultClient.Do(req)

	if err != nil {
		return fmt.Errorf("error with LoginPostOTP request: %s", err)
	}

	if err = raiseErrorCodeNotFound(res, []int{http.StatusOK}); err != nil {
		return err
	}

	var session SendOtpConfirmResp
	err = unmarshalResToStruct(res, &session)

	if err != nil {
		return err
	}

	c.Session = &session.Session

	return nil
}

func (c *Cult) GetQr() (*UniversalQRWidgetData, error) {
	req, err := http.NewRequest("GET", BaseAddr+"/api/v2/gymfit/universalCheckin?", nil)
	if err != nil {
		return nil, fmt.Errorf("error with GetQr request creation: %s", err)
	}
	req.Header = *getDefaultHeaders(c)

	req.Header.Set("At", c.Session.At)

	res, err := http.DefaultClient.Do(req)

	if err != nil {
		return nil, fmt.Errorf("error with GetQr request: %s", err)
	}

	if err = raiseErrorCodeNotFound(res, []int{http.StatusOK}); err != nil {
		return nil, err
	}

	var resp UniversalQrResp
	err = unmarshalResToStruct(res, &resp)

	if err != nil {
		return nil, err
	}

	if len(resp.Widgets) > 0 && resp.Widgets[0].WidgetType == "QR_WIDGET" {
		var qrData UniversalQRWidgetData
		if err := json.Unmarshal(resp.Widgets[0].Data, &qrData); err != nil {
			panic(err)
		}

		return &qrData, nil
	}

	return nil, fmt.Errorf("couldn't find qr widget in response, whole body: %v", resp)
}

func (c *Cult) Logout() error {
	req, err := http.NewRequest("GET", BaseAddr+"/api/auth/logout", nil)
	if err != nil {
		return fmt.Errorf("error with Logout request creation: %s", err)
	}
	req.Header = *getDefaultHeaders(c)

	req.Header.Set("At", c.Session.At)

	res, err := http.DefaultClient.Do(req)

	if err != nil {
		return fmt.Errorf("error with Logout request: %s", err)
	}

	if err = raiseErrorCodeNotFound(res, []int{http.StatusOK}); err != nil {
		return err
	}

	return nil
}

func (c *Cult) RefreshQr(refreshUrl string) (*RefreshQRResp, error) {
	url := BaseAddr + "/api" + refreshUrl
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error with RefreshQr request creation: %s", err)
	}
	req.Header = *getDefaultHeaders(c)

	req.Header.Set("At", c.Session.At)

	res, err := http.DefaultClient.Do(req)

	if err != nil {
		return nil, fmt.Errorf("error with RefreshQr request: %s", err)
	}

	if err = raiseErrorCodeNotFound(res, []int{http.StatusOK}); err != nil {
		return nil, err
	}

	var resp RefreshQRResp
	err = unmarshalResToStruct(res, &resp)

	if err != nil {
		return nil, err
	}

	return &resp, nil
}
