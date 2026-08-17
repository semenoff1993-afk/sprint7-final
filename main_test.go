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

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	// Получаем общее количество кафе в Москве из глобальной переменной
	totalMoscow := len(cafeList["moscow"])

	requests := []struct {
		count int // передаваемое значение count
		want  int // ожидаемое количество кафе в ответе
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: totalMoscow},
	}

	for _, req := range requests {
		t.Run(fmt.Sprintf("count=%d", req.count), func(t *testing.T) {
			url := fmt.Sprintf("/cafe?city=moscow&count=%d", req.count)
			request := httptest.NewRequest("GET", url, nil)
			responseRecorder := httptest.NewRecorder()

			handler.ServeHTTP(responseRecorder, request)

			// Проверяем, что запрос успешен (используем require по ТЗ)
			require.Equal(t, http.StatusOK, responseRecorder.Code)

			body := strings.TrimSpace(responseRecorder.Body.String())

			var count int
			if body != "" {
				list := strings.Split(body, ",")
				count = len(list)
			} else {
				count = 0
			}

			// Проверяем корректность возвращенного количества
			assert.Equal(t, req.want, count)
		})
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, req := range requests {
		t.Run(fmt.Sprintf("search=%s", req.search), func(t *testing.T) {
			url := fmt.Sprintf("/cafe?city=moscow&search=%s", req.search)
			request := httptest.NewRequest("GET", url, nil)
			responseRecorder := httptest.NewRecorder()

			handler.ServeHTTP(responseRecorder, request)

			// Проверяем, что запрос успешен
			require.Equal(t, http.StatusOK, responseRecorder.Code)

			body := strings.TrimSpace(responseRecorder.Body.String())

			var cafes []string
			if body != "" {
				cafes = strings.Split(body, ",")
			}

			// Проверяем количество найденных кафе
			assert.Equal(t, req.wantCount, len(cafes))

			// Проверяем, что в каждом ответе содержится искомая строка (без учета регистра)
			for _, cafe := range cafes {
				cafeLower := strings.ToLower(cafe)
				searchLower := strings.ToLower(req.search)

				assert.True(t, strings.Contains(cafeLower, searchLower),
					fmt.Sprintf("Ожидалось, что кафе '%s' содержит строку '%s'", cafe, req.search))
			}
		})
	}
}