package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeCount(t *testing.T) {
	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, len(cafeList["moscow"])},
	}

	for _, reqw := range requests {
		t.Run(fmt.Sprintf("count=%d", reqw.count), func(t *testing.T) {
			url := fmt.Sprintf("/cafe?city=moscow&count=%d", reqw.count)
			req, err := http.NewRequest("GET", url, nil)
			require.NoError(t, err)
			rr := httptest.NewRecorder()
			mainHandle(rr, req)
			require.Equal(t, http.StatusOK, rr.Code)
			body := strings.TrimSpace(rr.Body.String())
			var cafes []string
			if body != "" {
				cafes = strings.Split(body, ",")
			} else {
				cafes = []string{}
			}
			assert.Equal(t, reqw.want, len(cafes), "Неверное количество кафе для count=%d", reqw.count)
		})
	}
}

func TestCafeSearch(t *testing.T) {
	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}
	for _, reqw := range requests {
		t.Run(fmt.Sprintf("search=%s", reqw.search), func(t *testing.T) {
			url := fmt.Sprintf("/cafe?city=moscow&search=%s", reqw.search)
			req, err := http.NewRequest("GET", url, nil)
			require.NoError(t, err)
			rr := httptest.NewRecorder()
			mainHandle(rr, req)
			require.Equal(t, http.StatusOK, rr.Code)
			body := strings.TrimSpace(rr.Body.String())
			var cafes []string
			if body != "" {
				cafes = strings.Split(body, ",")
			} else {
				cafes = []string{}
			}
			assert.Equal(t, reqw.wantCount, len(cafes), "Неверное количество кафе для search=%s", reqw.search)
			for _, cafe := range cafes {
				cafeLower := strings.ToLower(cafe)
				searchLower := strings.ToLower(reqw.search)
				assert.True(t, strings.Contains(cafeLower, searchLower),
					"Кафе '%s' не содержит строку '%s'", cafe, reqw.search)
			}
		})
	}
}

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}
