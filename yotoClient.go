package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
)

type yotoClient struct {
	client *http.Client
}

func newYotoClient(client *http.Client) *yotoClient {

	y := yotoClient{client: client}

	return &y
}

type devices struct {
	Devices []device `json:"devices"`
}

type device struct {
	Name, Description, DeviceFamily, DeviceGroup, DeviceId, DeviceType string
	Config                                                             map[string]interface{} `json:"config"`
}

type deviceConfig struct {
	Device device
}

type response struct {
	Status string    `json:"status"`
	Error  yotoError `json:"error"`
}

type yotoError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (y yotoClient) getDevices() (*devices, error) {
	resp, err := y.client.Get("https://api.yotoplay.com/device-v2/devices/mine")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data := devices{}
	if err != nil {
		return nil, err
	}

	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(respData, &data)
	if err != nil {
		return nil, err
	}

	return &data, nil
}

func (y yotoClient) getDeviceConfig(deviceId string) (*deviceConfig, error) {

	resp, err := y.client.Get("https://api.yotoplay.com/device-v2/" + deviceId + "/config")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	data := deviceConfig{}
	err = json.Unmarshal(respData, &data)
	if err != nil {
		return nil, err
	}

	return &data, nil
}

func (y yotoClient) updateDeviceConfig(config *deviceConfig) (*response, error) {

	jsonData, err := json.Marshal(config.Device)
	if err != nil {
		log.Fatal(err)
	}

	req, err := http.NewRequest("PUT", "https://api.yotoplay.com/device-v2/"+config.Device.DeviceId+"/config", bytes.NewReader(jsonData))
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := y.client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	data := response{}
	err = json.Unmarshal(respData, &data)
	if err != nil {
		return nil, err
	}

	return &data, nil
}

func (y yotoClient) patchDeviceConfigFields(device device, patch map[string]interface{}) (*response, error) {

	confg, err := y.getDeviceConfig(device.DeviceId)
	if err != nil {
		return nil, err
	}

	for k, v := range patch {
		confg.Device.Config[k] = v
	}

	return y.updateDeviceConfig(confg)
}
