package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

//go:embed page.html
var pageTemplate string

const variantBase64Table = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/="

func variantBase64Encode(bs []byte) string {
	var result strings.Builder
	blocks, left := len(bs)/3, len(bs)%3
	for i := 0; i < blocks; i++ {
		codingInt := uint32(bs[3*i]) | uint32(bs[3*i+1])<<8 | uint32(bs[3*i+2])<<16
		result.WriteByte(variantBase64Table[codingInt&0x3f])
		result.WriteByte(variantBase64Table[(codingInt>>6)&0x3f])
		result.WriteByte(variantBase64Table[(codingInt>>12)&0x3f])
		result.WriteByte(variantBase64Table[(codingInt>>18)&0x3f])
	}
	if left == 1 {
		codingInt := uint32(bs[3*blocks])
		result.WriteByte(variantBase64Table[codingInt&0x3f])
		result.WriteByte(variantBase64Table[(codingInt>>6)&0x3f])
	} else if left == 2 {
		codingInt := uint32(bs[3*blocks]) | uint32(bs[3*blocks+1])<<8
		result.WriteByte(variantBase64Table[codingInt&0x3f])
		result.WriteByte(variantBase64Table[(codingInt>>6)&0x3f])
		result.WriteByte(variantBase64Table[(codingInt>>12)&0x3f])
	}
	return result.String()
}

func encryptBytes(key uint32, bs []byte) []byte {
	result := make([]byte, len(bs))
	for i := range bs {
		result[i] = bs[i] ^ byte((key>>8)&0xff)
		key = uint32(result[i])&key | 0x482D
	}
	return result
}

func buildLicenseZip(user string, major, minor int) ([]byte, error) {
	licenseStr := fmt.Sprintf("%d#%s|%d%d#%d#%d3%d6%d#%d#%d#%d#",
		1, user, major, minor, 1, major, minor, minor, 0, 0, 0)
	encoded := variantBase64Encode(encryptBytes(0x787, []byte(licenseStr)))

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("Pro.key")
	if err != nil {
		return nil, err
	}
	if _, err := w.Write([]byte(encoded)); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

var page = template.Must(template.New("page").Parse(pageTemplate))

type pageData struct {
	Error    string
	Username string
	Version  string
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = page.Execute(w, pageData{})
}

func generateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	user := strings.TrimSpace(r.FormValue("username"))
	version := strings.TrimSpace(r.FormValue("version"))

	render := func(errMsg string) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = page.Execute(w, pageData{Error: errMsg, Username: user, Version: version})
	}

	if user == "" {
		render("用户名不能为空。")
		return
	}
	if len(user) > 64 {
		render("用户名长度不能超过 64 个字符。")
		return
	}
	if strings.ContainsAny(user, "#|") {
		render("用户名不能包含 # 或 | 字符。")
		return
	}
	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		render("版本号格式不正确，应类似 10.9。")
		return
	}
	major, err1 := strconv.Atoi(parts[0])
	minor, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || major < 0 || minor < 0 {
		render("版本号格式不正确，应使用数字，例如 10.9。")
		return
	}

	data, err := buildLicenseZip(user, major, minor)
	if err != nil {
		http.Error(w, "生成失败: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=\"Custom.mxtpro\"")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = w.Write(data)
}

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	flag.Parse()
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/generate", generateHandler)
	log.Printf("MobaXterm license generator listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}
