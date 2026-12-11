package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"

	//"net/url"
	"strings"
	"testing"
	//"checkHandler"
)

func TestRejectingGet(t *testing.T){
	request :=  httptest.NewRequest(http.MethodGet,"/api/check",nil)
	recorder := httptest.NewRecorder()

	checkHandler(recorder,request)
	if recorder.Code != http.StatusMethodNotAllowed{
		t.Fatalf("expected status %d, got %d",http.StatusMethodNotAllowed,recorder.Code)
	}
}

func TestRejectingInvalidJson(t *testing.T){
	body := strings.NewReader("{bad json")
	request := httptest.NewRequest(http.MethodPost,"/api/check",body)
	request.Header.Set("Content-Type","application/json")
	recorder := httptest.NewRecorder()

	checkHandler(recorder,request)
	if recorder.Code != http.StatusBadRequest{
		t.Fatalf("expected status %d, got %d",http.StatusBadRequest,recorder.Code)
	}
}

func TestRejectingInvalidUrls(t *testing.T){
	/*tests := []struct{
		name string
		url  string
	}{
		{name:"missing host",url:"https://"},
		{name: "unsupported scheme",url: "ftp://example.com"},
		{name: "plain text",url: "not-a-url"},
	}*/		

	urls :=[]string{
		"https://",
		"ftp://example.com",
		"no-url",
	}

	for _,url := range urls{
		t.Run(url,func(t *testing.T)  {
			body,_ := json.Marshal(checkRequest{URL: url})

			request := httptest.NewRequest(http.MethodPost,"/api/check",bytes.NewReader(body),)	
			
			recorder := httptest.NewRecorder()
			checkHandler(recorder,request)

			if recorder.Code != http.StatusBadRequest{
				t.Errorf("expected 400,got %d",recorder.Code)
			}
		})
	}


	/*
	for _,test := range tests{
		t.Run(test.name,func(t *testing.T) {
			body := strings.NewReader(
				`{"url":"`+ test.url + `"}`,
			)

			request := httptest.NewRequest(http.MethodPost,"/api/check",body,)
			recorder := httptest.NewRecorder()

			checkHandler(recorder,request)
			if recorder.Code != http.StatusBadRequest{
				t.Fatalf("except status %d, got %d",http.StatusBadRequest,recorder.Code,)
			}
		})
	}*/
		
}


