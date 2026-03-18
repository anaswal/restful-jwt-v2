package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
)

func Test_handleGetParams(t *testing.T) {
	type args struct {
		params string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "Test get params product 1",
			args: args{
				params: "1",
			},
			want: "Product 1",
		},
		{
			name: "Test get params product 2",
			args: args{
				params: "2",
			},
			want: "Product 2",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "http://localhost:8080/product/"+tt.args.params, nil)
			recorder := httptest.NewRecorder()
			handleGetParams(recorder, request, httprouter.Params{
				{
					Key:   "id",
					Value: tt.args.params,
				},
			})

			response := recorder.Result()
			body, _ := io.ReadAll(response.Body)
			bodyString := string(body)
			assert.Equal(t, tt.want, bodyString)
		})
	}
}

func Test_handleGet(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{
			name: "Test get method",
			want: "Hello Get",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "http://localhost:8080/", nil)
			recorder := httptest.NewRecorder()
			handleGet(recorder, request, nil)

			response := recorder.Result()
			body, _ := io.ReadAll(response.Body)
			bodyString := string(body)
			assert.Equal(t, tt.want, bodyString)
		})
	}
}

func Test_handlePost(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{
			name: "Test post method",
			want: "Hello Post",
		},
	}
	for _, tt := range tests {
		request := httptest.NewRequest(http.MethodPost, "http://localhost:8080/", nil)
		recorder := httptest.NewRecorder()
		handlePost(recorder, request, nil)

		response := recorder.Result()
		body, _ := io.ReadAll(response.Body)
		bodyString := string(body)
		assert.Equal(t, tt.want, bodyString)
	}
}
