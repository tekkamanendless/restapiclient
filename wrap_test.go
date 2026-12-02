package restapiclient

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tekkamanendless/restapiclient/tag/query"
)

func TestGetCanonicalContentType(t *testing.T) {
	rows := []struct {
		description string
		input       string
		output      string
	}{
		{
			description: "empty",
			input:       "",
			output:      "",
		},
		{
			description: "unhandled",
			input:       "custom/x-custom",
			output:      "custom/x-custom",
		},
		{
			description: "unhandled with encoding",
			input:       "custom/x-custom; charset=utf-8",
			output:      "custom/x-custom",
		},
		{
			description: "text/plain",
			input:       "text/plain",
			output:      "text/plain",
		},
		{
			description: "text/custom",
			input:       "text/custom",
			output:      "text/plain",
		},
		{
			description: "text/xml",
			input:       "text/xml",
			output:      "application/xml",
		},
		{
			description: "application/xml",
			input:       "application/xml",
			output:      "application/xml",
		},
		{
			description: "application/xhtml+xml",
			input:       "application/xhtml+xml",
			output:      "application/xml",
		},
		{
			description: "application/rss+xml",
			input:       "application/rss+xml",
			output:      "application/xml",
		},
		{
			description: "application/atom+xml",
			input:       "application/atom+xml",
			output:      "application/xml",
		},
		{
			description: "application/soap+xml",
			input:       "application/soap+xml",
			output:      "application/xml",
		},
		{
			description: "application/json+xml",
			input:       "application/json+xml",
			output:      "application/xml",
		},
		{
			description: "text/json",
			input:       "text/json",
			output:      "application/json",
		},
		{
			description: "application/json",
			input:       "application/json",
			output:      "application/json",
		},
		{
			description: "application/json; charset=utf-8",
			input:       "application/json; charset=utf-8",
			output:      "application/json",
		},
		{
			description: "application/xml+json",
			input:       "application/xml+json",
			output:      "application/json",
		},
		{
			description: "application/manifest+json",
			input:       "application/manifest+json",
			output:      "application/json",
		},
	}
	for _, row := range rows {
		t.Run(row.description, func(t *testing.T) {
			output := getCanonicalContentType(row.input)
			assert.Equal(t, row.output, output)
		})
	}
}

type JustDate time.Time

var _ fmt.Stringer = (*JustDate)(nil)

func (j JustDate) String() string {
	return time.Time(j).Format("2006-01-02")
}

type SplitDate time.Time

var _ query.QueryEncoder = (*SplitDate)(nil)

func (j SplitDate) EncodeValues(key string, v *url.Values) error {
	v.Set(key+"-date", time.Time(j).Format("2006-01-02"))
	v.Set(key+"-time", time.Time(j).Format("15:04:05"))
	return nil
}

func TestParseRequestInput(t *testing.T) {
	t.Run("Trivial", func(t *testing.T) {
		input := struct{}{}
		requestInput, err := ParseRequestInput(input)
		require.NoError(t, err)
		require.Equal(t, RequestInput{
			Method:      http.MethodGet,
			QueryParams: url.Values{},
			Headers:     http.Header{},
		}, requestInput)
	})
	t.Run("Unsupported tag", func(t *testing.T) {
		input := struct {
			_ string `api:"bogus"`
		}{}
		_, err := ParseRequestInput(input)
		require.Error(t, err)
	})
	t.Run("Method", func(t *testing.T) {
		t.Run("Fixed", func(t *testing.T) {
			input := struct {
				_ string `api:"httpmethod:GET"`
			}{}
			requestInput, err := ParseRequestInput(input)
			require.NoError(t, err)
			require.Equal(t, RequestInput{
				Method:      http.MethodGet,
				QueryParams: url.Values{},
				Headers:     http.Header{},
			}, requestInput)
		})
		t.Run("Dynamic", func(t *testing.T) {
			input := struct {
				Method string `api:"httpmethod"`
			}{
				Method: http.MethodDelete,
			}
			requestInput, err := ParseRequestInput(input)
			require.NoError(t, err)
			require.Equal(t, RequestInput{
				Method:      http.MethodDelete,
				QueryParams: url.Values{},
				Headers:     http.Header{},
			}, requestInput)
		})
	})
	t.Run("Path", func(t *testing.T) {
		t.Run("Simple", func(t *testing.T) {
			input := struct {
				_ string `api:"httppath:/v1/contacts"`
			}{}
			requestInput, err := ParseRequestInput(input)
			require.NoError(t, err)
			require.Equal(t, RequestInput{
				Method:      http.MethodGet,
				Path:        "/v1/contacts",
				QueryParams: url.Values{},
				Headers:     http.Header{},
			}, requestInput)
		})
		t.Run("Dynamic", func(t *testing.T) {
			input := struct {
				Path string `api:"httppath"`
			}{
				Path: "/v1/contacts",
			}
			requestInput, err := ParseRequestInput(input)
			require.NoError(t, err)
			require.Equal(t, RequestInput{
				Method:      http.MethodGet,
				Path:        "/v1/contacts",
				QueryParams: url.Values{},
				Headers:     http.Header{},
			}, requestInput)
		})
		t.Run("Missing param", func(t *testing.T) {
			input := struct {
				_ string `api:"httppath:/v1/contacts/{id}"`
			}{}
			requestInput, err := ParseRequestInput(input)
			require.NoError(t, err)
			assert.Equal(t, "/v1/contacts/{id}", requestInput.Path)
		})
		t.Run("Proper params", func(t *testing.T) {
			input := struct {
				_ string `api:"httppath:/v1/contacts/{id}"`

				ID string `api:"path:id"`
			}{
				ID: "123",
			}
			requestInput, err := ParseRequestInput(input)
			require.NoError(t, err)
			assert.Equal(t, "/v1/contacts/123", requestInput.Path)
		})
	})
	t.Run("QueryParams", func(t *testing.T) {
		t.Run("Legacy API format", func(t *testing.T) {
			t.Run("Simple", func(t *testing.T) {
				input := struct {
					Limit int    `api:"query:limit"`
					Name  string `api:"query:name"`
				}{
					Limit: 10,
					Name:  "John",
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method: http.MethodGet,
					QueryParams: url.Values{
						"limit": {"10"},
						"name":  {"John"},
					},
					Headers: http.Header{},
				}, requestInput)
			})
			t.Run("Empty", func(t *testing.T) {
				input := struct {
					Limit int    `api:"query:limit"`
					Name  string `api:"query:name"`
				}{}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method: http.MethodGet,
					QueryParams: url.Values{
						"limit": {"0"},
						"name":  {""},
					},
					Headers: http.Header{},
				}, requestInput)
			})
			t.Run("OmitEmpty", func(t *testing.T) {
				input := struct {
					Limit int    `api:"query:limit,omitempty"`
					Name  string `api:"query:name,omitempty"`
				}{}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodGet,
					QueryParams: url.Values{},
					Headers:     http.Header{},
				}, requestInput)
			})
			t.Run("Lists", func(t *testing.T) {
				t.Run("Simple", func(t *testing.T) {
					input := struct {
						MultipleValues []string `api:"query:multiple_values"`
						SingleValue    []string `api:"query:single_value,comma"`
					}{
						MultipleValues: []string{"value1", "value2"},
						SingleValue:    []string{"value1", "value2"},
					}
					requestInput, err := ParseRequestInput(input)
					require.NoError(t, err)
					require.Equal(t, RequestInput{
						Method: http.MethodGet,
						QueryParams: url.Values{
							"multiple_values": {"value1", "value2"},
							"single_value":    {"value1,value2"},
						},
						Headers: http.Header{},
					}, requestInput)
				})
				t.Run("Empty", func(t *testing.T) {
					input := struct {
						MultipleValues []string `api:"query:multiple_values"`
						SingleValue    []string `api:"query:single_value,comma"`
					}{}
					requestInput, err := ParseRequestInput(input)
					require.NoError(t, err)
					require.Equal(t, RequestInput{
						Method: http.MethodGet,
						QueryParams: url.Values{
							"single_value": {""},
						},
						Headers: http.Header{},
					}, requestInput)
				})
				t.Run("OmitEmpty", func(t *testing.T) {
					input := struct {
						MultipleValues []string `api:"query:multiple_values,omitempty"`
						SingleValue    []string `api:"query:single_value,comma,omitempty"`
					}{}
					requestInput, err := ParseRequestInput(input)
					require.NoError(t, err)
					require.Equal(t, RequestInput{
						Method:      http.MethodGet,
						QueryParams: url.Values{},
						Headers:     http.Header{},
					}, requestInput)
				})
			})
			t.Run("Custom", func(t *testing.T) {
				t.Run("JustDate", func(t *testing.T) {
					input := struct {
						Date  JustDate   `api:"query:date"`
						Dates []JustDate `api:"query:dates"`
					}{
						Date: JustDate(time.Date(2026, time.January, 1, 12, 30, 0, 0, time.UTC)),
						Dates: []JustDate{
							JustDate(time.Date(2026, time.January, 1, 12, 30, 0, 0, time.UTC)),
							JustDate(time.Date(2026, time.January, 2, 12, 30, 0, 0, time.UTC)),
						},
					}
					requestInput, err := ParseRequestInput(input)
					require.NoError(t, err)
					require.Equal(t, RequestInput{
						Method: http.MethodGet,
						QueryParams: url.Values{
							"date":  {"2026-01-01"},
							"dates": {"2026-01-01", "2026-01-02"},
						},
						Headers: http.Header{},
					}, requestInput)
				})
				t.Run("SplitDate", func(t *testing.T) {
					input := struct {
						Date SplitDate `api:"query:date"`
					}{
						Date: SplitDate(time.Date(2026, time.January, 1, 12, 30, 0, 0, time.UTC)),
					}
					requestInput, err := ParseRequestInput(input)
					require.NoError(t, err)
					require.Equal(t, RequestInput{
						Method: http.MethodGet,
						QueryParams: url.Values{
							"date-date": {"2026-01-01"},
							"date-time": {"12:30:00"},
						},
						Headers: http.Header{},
					}, requestInput)
				})
			})
		})
		t.Run("Modern query format", func(t *testing.T) {
			t.Run("Simple", func(t *testing.T) {
				input := struct {
					Limit int    `query:"limit"`
					Name  string `query:"name"`
				}{
					Limit: 10,
					Name:  "John",
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method: http.MethodGet,
					QueryParams: url.Values{
						"limit": {"10"},
						"name":  {"John"},
					},
					Headers: http.Header{},
				}, requestInput)
			})
			t.Run("Empty", func(t *testing.T) {
				input := struct {
					Limit int    `query:"limit"`
					Name  string `query:"name"`
				}{}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method: http.MethodGet,
					QueryParams: url.Values{
						"limit": {"0"},
						"name":  {""},
					},
					Headers: http.Header{},
				}, requestInput)
			})
			t.Run("OmitEmpty", func(t *testing.T) {
				input := struct {
					Limit int    `query:"limit,omitempty"`
					Name  string `query:"name,omitempty"`
				}{}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodGet,
					QueryParams: url.Values{},
					Headers:     http.Header{},
				}, requestInput)
			})
			t.Run("Lists", func(t *testing.T) {
				t.Run("Simple", func(t *testing.T) {
					input := struct {
						MultipleValues []string `query:"multiple_values"`
						SingleValue    []string `query:"single_value,comma"`
					}{
						MultipleValues: []string{"value1", "value2"},
						SingleValue:    []string{"value1", "value2"},
					}
					requestInput, err := ParseRequestInput(input)
					require.NoError(t, err)
					require.Equal(t, RequestInput{
						Method: http.MethodGet,
						QueryParams: url.Values{
							"multiple_values": {"value1", "value2"},
							"single_value":    {"value1,value2"},
						},
						Headers: http.Header{},
					}, requestInput)
				})
				t.Run("Empty", func(t *testing.T) {
					input := struct {
						MultipleValues []string `query:"multiple_values"`
						SingleValue    []string `query:"single_value,comma"`
					}{}
					requestInput, err := ParseRequestInput(input)
					require.NoError(t, err)
					require.Equal(t, RequestInput{
						Method: http.MethodGet,
						QueryParams: url.Values{
							"single_value": {""},
						},
						Headers: http.Header{},
					}, requestInput)
				})
				t.Run("OmitEmpty", func(t *testing.T) {
					input := struct {
						MultipleValues []string `query:"multiple_values,omitempty"`
						SingleValue    []string `query:"single_value,comma,omitempty"`
					}{}
					requestInput, err := ParseRequestInput(input)
					require.NoError(t, err)
					require.Equal(t, RequestInput{
						Method:      http.MethodGet,
						QueryParams: url.Values{},
						Headers:     http.Header{},
					}, requestInput)
				})
			})
			t.Run("Custom", func(t *testing.T) {
				t.Run("JustDate", func(t *testing.T) {
					input := struct {
						Date  JustDate   `query:"date"`
						Dates []JustDate `query:"dates"`
					}{
						Date: JustDate(time.Date(2026, time.January, 1, 12, 30, 0, 0, time.UTC)),
						Dates: []JustDate{
							JustDate(time.Date(2026, time.January, 1, 12, 30, 0, 0, time.UTC)),
							JustDate(time.Date(2026, time.January, 2, 12, 30, 0, 0, time.UTC)),
						},
					}
					requestInput, err := ParseRequestInput(input)
					require.NoError(t, err)
					require.Equal(t, RequestInput{
						Method: http.MethodGet,
						QueryParams: url.Values{
							"date":  {"2026-01-01"},
							"dates": {"2026-01-01", "2026-01-02"},
						},
						Headers: http.Header{},
					}, requestInput)
				})
				t.Run("SplitDate", func(t *testing.T) {
					input := struct {
						Date SplitDate `query:"date"`
					}{
						Date: SplitDate(time.Date(2026, time.January, 1, 12, 30, 0, 0, time.UTC)),
					}
					requestInput, err := ParseRequestInput(input)
					require.NoError(t, err)
					require.Equal(t, RequestInput{
						Method: http.MethodGet,
						QueryParams: url.Values{
							"date-date": {"2026-01-01"},
							"date-time": {"12:30:00"},
						},
						Headers: http.Header{},
					}, requestInput)
				})
			})
		})
	})
	t.Run("Headers", func(t *testing.T) {
		t.Run("Legacy API format", func(t *testing.T) {
			t.Run("Simple", func(t *testing.T) {
				input := struct {
					Authorization string `api:"header:Authorization"`
					ContentType   string `api:"header:Content-Type"`
				}{
					Authorization: "Bearer 1234567890",
					ContentType:   "application/json",
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodGet,
					QueryParams: url.Values{},
					Headers: http.Header{
						"Authorization": {"Bearer 1234567890"},
						"Content-Type":  {"application/json"},
					},
				}, requestInput)
			})
			t.Run("Mulitple", func(t *testing.T) {
				input := struct {
					Authorization string `api:"header:Authorization"`
					ContentType   string `api:"header:Content-Type"`
					ContentType2  string `api:"header:Content-Type"`
					_             string `api:"header:Content-Type:application/xml"`
				}{
					Authorization: "Bearer 1234567890",
					ContentType:   "application/json",
					ContentType2:  "text/plain",
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodGet,
					QueryParams: url.Values{},
					Headers: http.Header{
						"Authorization": {"Bearer 1234567890"},
						"Content-Type":  {"application/xml", "application/json", "text/plain"}, // Blank fields are processed first.
					},
				}, requestInput)
			})
			t.Run("Duplicate", func(t *testing.T) {
				input := struct {
					Authorization string `api:"header:Authorization"`
					ContentType   string `api:"header:Content-Type"`
					ContentType2  string `api:"header:Content-Type"`
				}{
					Authorization: "Bearer 1234567890",
					ContentType:   "application/json",
					ContentType2:  "application/json",
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodGet,
					QueryParams: url.Values{},
					Headers: http.Header{
						"Authorization": {"Bearer 1234567890"},
						"Content-Type":  {"application/json"},
					},
				}, requestInput)
			})
		})
		t.Run("Modern header format", func(t *testing.T) {
			t.Run("Simple", func(t *testing.T) {
				input := struct {
					Authorization string `header:"Authorization"`
					ContentType   string `header:"Content-Type"`
				}{
					Authorization: "Bearer 1234567890",
					ContentType:   "application/json",
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodGet,
					QueryParams: url.Values{},
					Headers: http.Header{
						"Authorization": {"Bearer 1234567890"},
						"Content-Type":  {"application/json"},
					},
				}, requestInput)
			})
			t.Run("Mulitple", func(t *testing.T) {
				input := struct {
					Authorization string `header:"Authorization"`
					ContentType   string `header:"Content-Type"`
					ContentType2  string `header:"Content-Type"`
					_             string `header:"Content-Type:application/xml"`
				}{
					Authorization: "Bearer 1234567890",
					ContentType:   "application/json",
					ContentType2:  "text/plain",
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodGet,
					QueryParams: url.Values{},
					Headers: http.Header{
						"Authorization": {"Bearer 1234567890"},
						"Content-Type":  {"application/xml", "application/json", "text/plain"}, // Blank fields are processed first.
					},
				}, requestInput)
			})
			t.Run("Duplicate", func(t *testing.T) {
				input := struct {
					Authorization string `header:"Authorization"`
					ContentType   string `header:"Content-Type"`
					ContentType2  string `header:"Content-Type"`
				}{
					Authorization: "Bearer 1234567890",
					ContentType:   "application/json",
					ContentType2:  "application/json",
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodGet,
					QueryParams: url.Values{},
					Headers: http.Header{
						"Authorization": {"Bearer 1234567890"},
						"Content-Type":  {"application/json"},
					},
				}, requestInput)
			})
		})
	})
	t.Run("Body prefix", func(t *testing.T) {
		t.Run("Fixed", func(t *testing.T) {
			input := struct {
				_ string `api:"bodyprefix:XXX"`
			}{}
			requestInput, err := ParseRequestInput(input)
			require.NoError(t, err)
			require.Equal(t, RequestInput{
				Method:      http.MethodGet,
				Body:        []byte("XXX"),
				QueryParams: url.Values{},
				Headers:     http.Header{},
			}, requestInput)
		})
		t.Run("Simple", func(t *testing.T) {
			input := struct {
				BodyPrefix string `api:"bodyprefix"`
			}{
				BodyPrefix: "XXX",
			}
			requestInput, err := ParseRequestInput(input)
			require.NoError(t, err)
			require.Equal(t, RequestInput{
				Method:      http.MethodGet,
				Body:        []byte("XXX"),
				QueryParams: url.Values{},
				Headers:     http.Header{},
			}, requestInput)
		})
	})
	t.Run("Body", func(t *testing.T) {
		t.Run("Raw", func(t *testing.T) {
			t.Run("String", func(t *testing.T) {
				input := struct {
					Body string `api:"body"`
				}{
					Body: "Hello, world!",
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte("Hello, world!"),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"text/plain"},
					},
				}, requestInput)
			})
			t.Run("*String", func(t *testing.T) {
				input := struct {
					Body *string `api:"body"`
				}{
					Body: new("Hello, world!"),
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte("Hello, world!"),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"text/plain"},
					},
				}, requestInput)
			})
			t.Run("Bytes", func(t *testing.T) {
				input := struct {
					Body []byte `api:"body"`
				}{
					Body: []byte("Hello, world!"),
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte("Hello, world!"),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"application/octet-stream"},
					},
				}, requestInput)
			})
			t.Run("*Bytes", func(t *testing.T) {
				input := struct {
					Body *[]byte `api:"body"`
				}{
					Body: new([]byte("Hello, world!")),
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte("Hello, world!"),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"application/octet-stream"},
					},
				}, requestInput)
			})
			t.Run("url.Values", func(t *testing.T) {
				input := struct {
					Body url.Values `api:"body"`
				}{
					Body: url.Values{"key1": {"value1"}},
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte("key1=value1"),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"application/x-www-form-urlencoded"},
					},
				}, requestInput)
			})
			t.Run("*url.Values", func(t *testing.T) {
				input := struct {
					Body *url.Values `api:"body"`
				}{
					Body: new(url.Values{"key1": {"value1"}}),
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte("key1=value1"),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"application/x-www-form-urlencoded"},
					},
				}, requestInput)
			})
		})
		t.Run("JSON", func(t *testing.T) {
			t.Run("Struct", func(t *testing.T) {
				input := struct {
					FirstName string `json:"first_name"`
					LastName  string `json:"last_name"`
				}{
					FirstName: "John",
					LastName:  "Doe",
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte(`{"first_name":"John","last_name":"Doe"}`),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"application/json"},
					},
				}, requestInput)
			})
			t.Run("RawBytes", func(t *testing.T) {
				input := struct {
					_    string   `api:"header:Content-Type:application/json"`
					Body RawBytes `api:"body"`
				}{
					Body: RawBytes([]byte(`{"first_name":"John","last_name":"Doe"}`)),
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte(`{"first_name":"John","last_name":"Doe"}`),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"application/json"},
					},
				}, requestInput)
			})
			t.Run("*RawBytes", func(t *testing.T) {
				input := struct {
					_    string    `api:"header:Content-Type:application/json"`
					Body *RawBytes `api:"body"`
				}{
					Body: new(RawBytes([]byte(`{"first_name":"John","last_name":"Doe"}`))),
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte(`{"first_name":"John","last_name":"Doe"}`),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"application/json"},
					},
				}, requestInput)
			})
		})
		t.Run("XML", func(t *testing.T) {
			t.Run("Struct", func(t *testing.T) {
				input := struct {
					XMLName   xml.Name `xml:"root"`
					FirstName string   `xml:"first_name"`
					LastName  string   `xml:"last_name"`
				}{
					FirstName: "John",
					LastName:  "Doe",
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte(`<root><first_name>John</first_name><last_name>Doe</last_name></root>`),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"application/xml"},
					},
				}, requestInput)
			})
			t.Run("Struct with prefix", func(t *testing.T) {
				input := struct {
					_         string   `api:"bodyprefix:<?xml?>"`
					XMLName   xml.Name `xml:"root"`
					FirstName string   `xml:"first_name"`
					LastName  string   `xml:"last_name"`
				}{
					FirstName: "John",
					LastName:  "Doe",
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte(`<?xml?><root><first_name>John</first_name><last_name>Doe</last_name></root>`),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"application/xml"},
					},
				}, requestInput)
			})
			t.Run("RawBytes", func(t *testing.T) {
				input := struct {
					_    string   `api:"header:Content-Type:application/xml"`
					Body RawBytes `api:"body"`
				}{
					Body: RawBytes([]byte(`<root><first_name>John</first_name><last_name>Doe</last_name></root>`)),
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte(`<root><first_name>John</first_name><last_name>Doe</last_name></root>`),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"application/xml"},
					},
				}, requestInput)
			})
			t.Run("*RawBytes", func(t *testing.T) {
				input := struct {
					_    string    `api:"header:Content-Type:application/xml"`
					Body *RawBytes `api:"body"`
				}{
					Body: new(RawBytes([]byte(`<root><first_name>John</first_name><last_name>Doe</last_name></root>`))),
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte(`<root><first_name>John</first_name><last_name>Doe</last_name></root>`),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"application/xml"},
					},
				}, requestInput)
			})
		})
		t.Run("Form", func(t *testing.T) {
			t.Run("Simple", func(t *testing.T) {
				input := struct {
					FirstName string `form:"first_name"`
					LastName  string `form:"last_name"`
				}{
					FirstName: "John",
					LastName:  "Doe",
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte("first_name=John&last_name=Doe"),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"application/x-www-form-urlencoded"},
					},
				}, requestInput)
			})
			t.Run("Implied ignore", func(t *testing.T) {
				input := struct {
					FirstName  string `form:"first_name"`
					MiddleName string
					LastName   string `form:"last_name"`
				}{
					FirstName:  "John",
					MiddleName: "Quincy",
					LastName:   "Doe",
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte("first_name=John&last_name=Doe"),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"application/x-www-form-urlencoded"},
					},
				}, requestInput)
			})
			t.Run("Explicit ignore", func(t *testing.T) {
				input := struct {
					FirstName  string `form:"first_name"`
					MiddleName string `form:"-"`
					LastName   string `form:"last_name"`
				}{
					FirstName:  "John",
					MiddleName: "Quincy",
					LastName:   "Doe",
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte("first_name=John&last_name=Doe"),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"application/x-www-form-urlencoded"},
					},
				}, requestInput)
			})
			t.Run("OmitEmpty", func(t *testing.T) {
				input := struct {
					FirstName  string `form:"first_name"`
					MiddleName string `form:"middle_name,omitempty"`
					LastName   string `form:"last_name"`
				}{
					FirstName:  "John",
					MiddleName: "",
					LastName:   "Doe",
				}
				requestInput, err := ParseRequestInput(input)
				require.NoError(t, err)
				require.Equal(t, RequestInput{
					Method:      http.MethodPost,
					Body:        []byte("first_name=John&last_name=Doe"),
					QueryParams: url.Values{},
					Headers: http.Header{
						"Content-Type": {"application/x-www-form-urlencoded"},
					},
				}, requestInput)
			})
			t.Run("Unexpected tag extra", func(t *testing.T) {
				input := struct {
					FirstName string `form:"first_name,bogus"`
					LastName  string `form:"last_name"`
				}{
					FirstName: "John",
					LastName:  "Doe",
				}
				_, err := ParseRequestInput(input)
				require.Error(t, err)
			})
		})
		t.Run("Body tag", func(t *testing.T) {
			input := struct {
				_ string `api:"header:Content-Type:application/json"`

				Body struct {
					FirstName  string `json:"first_name"`
					MiddleName string `json:"middle_name,omitempty"`
					LastName   string `json:"last_name"`
				} `api:"body"`
			}{
				Body: struct {
					FirstName  string `json:"first_name"`
					MiddleName string `json:"middle_name,omitempty"`
					LastName   string `json:"last_name"`
				}{
					FirstName: "John",
					LastName:  "Doe",
				},
			}
			requestInput, err := ParseRequestInput(input)
			require.NoError(t, err)
			require.Equal(t, RequestInput{
				Method:      http.MethodPost,
				Body:        []byte(`{"first_name":"John","last_name":"Doe"}`),
				QueryParams: url.Values{},
				Headers: http.Header{
					"Content-Type": {"application/json"},
				},
			}, requestInput)
		})
	})
	t.Run("Full", func(t *testing.T) {
		t.Run("Direct", func(t *testing.T) {
			input := struct {
				_             string `api:"httpmethod:POST"`
				_             string `api:"httppath:/v1/contacts"`
				Limit         int    `api:"query:limit"`
				Name          string `api:"query:name"`
				Authorization string `api:"header:Authorization"`
				ContentType   string `api:"header:Content-Type"`
				FirstName     string `json:"first_name"`
				LastName      string `json:"last_name"`
			}{
				Limit:         10,
				Name:          "John",
				Authorization: "Bearer 1234567890",
				ContentType:   "application/json",
				FirstName:     "John",
				LastName:      "Doe",
			}
			requestInput, err := ParseRequestInput(input)
			require.NoError(t, err)
			require.Equal(t, RequestInput{
				Method: http.MethodPost,
				Path:   "/v1/contacts",
				QueryParams: url.Values{
					"limit": {"10"},
					"name":  {"John"},
				},
				Headers: http.Header{
					"Authorization": {"Bearer 1234567890"},
					"Content-Type":  {"application/json"},
				},
				Body: []byte(`{"first_name":"John","last_name":"Doe"}`),
			}, requestInput)
		})
		t.Run("Embedded", func(t *testing.T) {
			type Meta struct {
				_ string `api:"httpmethod:POST"`
				_ string `api:"httppath:/v1/contacts"`
			}
			type Query struct {
				Limit int    `api:"query:limit"`
				Name  string `api:"query:name"`
			}
			type Header struct {
				Authorization string `api:"header:Authorization"`
				ContentType   string `api:"header:Content-Type"`
			}
			type Body struct {
				FirstName string `json:"first_name"`
				LastName  string `json:"last_name"`
			}
			type Full struct {
				Meta
				Query
				Header
				Body
			}
			input := struct {
				Full
			}{
				Full: Full{
					Query: Query{
						Limit: 10,
						Name:  "John",
					},
					Header: Header{
						Authorization: "Bearer 1234567890",
						ContentType:   "application/json",
					},
					Body: Body{
						FirstName: "John",
						LastName:  "Doe",
					},
				},
			}
			requestInput, err := ParseRequestInput(input)
			require.NoError(t, err)
			require.Equal(t, RequestInput{
				Method: http.MethodPost,
				Path:   "/v1/contacts",
				QueryParams: url.Values{
					"limit": {"10"},
					"name":  {"John"},
				},
				Headers: http.Header{
					"Authorization": {"Bearer 1234567890"},
					"Content-Type":  {"application/json"},
				},
				Body: []byte(`{"first_name":"John","last_name":"Doe"}`),
			}, requestInput)
		})
	})
}
