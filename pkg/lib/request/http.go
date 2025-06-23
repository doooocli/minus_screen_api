package request

import (
	"bytes"
	"io"
	"mime/multipart"
	"minus_screen_report/pkg/lib/config"
	"minus_screen_report/pkg/lib/log"
	"minus_screen_report/pkg/lib/request/com"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var (
	httpClient  *http.Client
	httpTimeout = config.Int("http.timeout", 30, "http time out second ")
)

func init() {
	loadHttpClient()
	config.OnReload(func() {
		loadHttpClient()
	})
}
func loadHttpClient() {
	t := http.DefaultTransport.(*http.Transport).Clone()
	httpClient = &http.Client{
		Timeout:   time.Duration(*httpTimeout) * time.Second,
		Transport: t,
	}
}
func Get(u string) (string, error) {
	defer log.RecoverPanic()
	u, err := url.QueryUnescape(u)
	if err != nil {
		return "", err
	}
	u = strings.Replace(u, "+", "%20", -1)
	log.Debug("HttpGet =>", u)
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return "", err
	}
	res, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	content, err := io.ReadAll(res.Body)
	res.Body.Close()
	log.Debug("HttpGet <=", string(content), err)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func Post(u string, data map[string]string) (string, error) {
	defer log.RecoverPanic()
	u, err := url.QueryUnescape(u)
	if err != nil {
		return "", err
	}
	values := make(url.Values)
	for k, v := range data {
		values.Add(k, v)
	}
	log.Debug("HttpPost =>", u, values.Encode())
	req, err := http.NewRequest("POST", u, strings.NewReader(values.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	content, err := io.ReadAll(res.Body)
	res.Body.Close()
	log.Debug("HttpPost <=", string(content), err)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func PostJson(u string, data map[string]interface{}) (string, error) {
	defer log.RecoverPanic()
	postData, _ := com.JsonEncode(data)
	nt := time.Now()
	log.Debug("HttpPostJson =>", u, postData)
	req, err := http.NewRequest("POST", u, bytes.NewBuffer([]byte(postData)))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	content, err := io.ReadAll(res.Body)
	log.Debug("HttpPostJson <=", string(content), err, " 耗时:", nt.Sub(time.Now()).String())
	res.Body.Close()
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func PostByContentType(u string, contentType string, data string) (string, error) {
	defer log.RecoverPanic()
	u, err := url.QueryUnescape(u)
	if err != nil {
		return "", err
	}
	log.Debug("HttpPost =>", u, data)
	req, err := http.NewRequest("POST", u, strings.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", contentType)
	res, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	content, err := io.ReadAll(res.Body)
	res.Body.Close()
	log.Debug("HttpPost <=", string(content), err)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func PostByHeader(u string, data map[string]interface{}, header map[string]string) (string, error) {
	defer log.RecoverPanic()
	postData, _ := com.JsonEncode(data)
	log.Debug("HttpPostByHeader =>", u, postData, header)
	req, err := http.NewRequest("POST", u, bytes.NewBuffer([]byte(postData)))
	if err != nil {
		return "", err
	}
	//req.Header.Set("Content-Type", "application/json")
	if len(header) > 0 {
		for _k, _v := range header {
			req.Header.Set(_k, _v)
		}
	}
	res, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	content, err := io.ReadAll(res.Body)
	log.Debug("HttpPostByHeader <=", string(content), err)
	res.Body.Close()
	if err != nil {
		return "", err
	}
	return string(content), nil
}

var (
	_uploadClient *http.Client
)

func HttpUploadFile(url string, params map[string]string, filename string, file io.Reader) ([]byte, error) {
	if _uploadClient == nil {
		_uploadClient = &http.Client{
			Timeout: 30 * time.Second, // 请求超时时间
		}
	}
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	// 在表单中创建一个文件字段
	formFile, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return nil, err
	}
	// 读取文件内容到表单文件字段
	_, err = io.Copy(formFile, file)
	if err != nil {
		return nil, err
	}
	// 将其他参数写入到表单
	for key, val := range params {
		_ = writer.WriteField(key, val)
	}
	if err = writer.Close(); err != nil {
		return nil, err
	}
	// 构造请求对象
	req, err := http.NewRequest("POST", url, body)
	if err != nil {
		return nil, err
	}
	//req.Header.Set("Content-Type","multipart/form-data")
	req.Header.Add("Content-Type", writer.FormDataContentType())
	// 发送请求
	resp, err := _uploadClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}
