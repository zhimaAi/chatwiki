// Copyright © 2016- 2025 Wuhan Sesame Small Customer Service Network Technology Co., Ltd.

package business

import (
	"bytes"
	"chatwiki/internal/app/user_domain_service/define"
	"chatwiki/internal/pkg/lib_web"
	"crypto/rand"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
	"github.com/zhimaAi/go_tools/logs"
)

type SaveCertReq struct {
	Url               string `form:"url" json:"url" binding:"required"`
	SslCertificate    string `form:"ssl_certificate" json:"ssl_certificate" binding:"required"`
	SslCertificateKey string `form:"ssl_certificate_key" json:"ssl_certificate_key" binding:"required"`
	Label             string `form:"label" json:"label"`
}

func SaveCert(c *gin.Context) {
	var (
		req = SaveCertReq{}
		err error
	)
	if err = c.ShouldBind(&req); err != nil {
		c.String(http.StatusOK, lib_web.FmtJson(nil, err))
		return
	}
	if err = writeConf(req.Url, req.Label, &req); err != nil {
		logs.Error(err.Error())
		c.String(http.StatusOK, lib_web.FmtJson(nil, err))
		return
	}
	if output, code, err := reloadNginx(); err != nil {
		logs.Error("output:%s,code:%d,err:%s", output, code, err.Error())
		_ = deleteFile(req.Url)
		reloadNginx()
		c.String(http.StatusOK, lib_web.FmtJson(nil, err))
		return
	}

	c.String(http.StatusOK, lib_web.FmtJson(nil, nil))
}

type SaveConfReq struct {
	Url   string `form:"url" json:"url" binding:"required"`
	Label string `form:"label" json:"label"`
}

func SaveConf(c *gin.Context) {
	var (
		req = SaveConfReq{}
		err error
	)
	if err = c.ShouldBind(&req); err != nil {
		c.String(http.StatusOK, lib_web.FmtJson(nil, err))
		return
	}
	if err = writeConf(req.Url, req.Label, nil); err != nil {
		logs.Error(err.Error())
		c.String(http.StatusOK, lib_web.FmtJson(nil, err))
		return
	}
	if output, code, err := reloadNginx(); err != nil {
		logs.Error("output:%s,code:%d,err:%s", output, code, err.Error())
		_ = deleteFile(req.Url)
		reloadNginx()
		c.String(http.StatusOK, lib_web.FmtJson(nil, err))
		return
	}

	c.String(http.StatusOK, lib_web.FmtJson(nil, nil))
}

const (
	confDir = "/etc/nginx/conf.d"
	certDir = "/etc/nginx/cert"
)

func writeConf(domain, label string, cert *SaveCertReq) error {
	if err := lib_web.ValidateDiyDomain(domain); err != nil {
		return err
	}
	isRobot := cast.ToInt(label) == define.RobotDomainLabel
	upstream := define.Config.ChatWiki[`host`] + `:` + define.Config.ChatWiki[`port`]
	if isRobot {
		upstream = define.Config.ChatWiki[`host`] + `:` + define.Config.ChatWiki[`port_h5`]
	}

	// tpl
	httpConf := `
server {
	listen 80;
	server_name %s;

	#error_log /var/log/nginx/%s.error.log;
	#access_log /var/log/nginx/%s.access.log;
	# open docs域名访问时
	%s
	location / {
		proxy_pass http://%s; 
	  %s  proxy_set_header Host $http_host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forward-For $remote_addr;
        proxy_cache off;  # 关闭缓存
        proxy_buffering off;  # 关闭代理缓冲
        chunked_transfer_encoding on;  # 开启分块传输编码
        tcp_nopush on;  # 开启TCP NOPUSH选项，禁止Nagle算法
        tcp_nodelay on;  # 开启TCP NODELAY选项，禁止延迟ACK算法
        keepalive_timeout 300s;  # 设定keep-alive超时时间为300秒
        proxy_connect_timeout 300s;
        proxy_send_timeout    300s;
        proxy_read_timeout    300s;
	}
}
`
	httpsConf := `
server {
	listen 443 ssl;
	server_name %s;

	ssl_certificate cert/%s.crt;
	ssl_certificate_key cert/%s.key;
	ssl_session_timeout 5m;
	ssl_ciphers ECDHE-RSA-AES128-GCM-SHA256:ECDHE:ECDH:AES:HIGH:!NULL:!aNULL:!MD5:!ADH:!RC4;
	ssl_protocols TLSv1 TLSv1.1 TLSv1.2;
	ssl_prefer_server_ciphers on;

	#error_log /var/log/nginx/%s.error.log;
	#access_log /var/log/nginx/%s.access.log;
	# open docs域名访问时
	%s
	location / {
		proxy_pass http://%s; 
	  %s proxy_set_header Host $http_host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forward-For $remote_addr;
        proxy_cache off;  # 关闭缓存
        proxy_buffering off;  # 关闭代理缓冲
        chunked_transfer_encoding on;  # 开启分块传输编码
        tcp_nopush on;  # 开启TCP NOPUSH选项，禁止Nagle算法
        tcp_nodelay on;  # 开启TCP NODELAY选项，禁止延迟ACK算法
        keepalive_timeout 300s;  # 设定keep-alive超时时间为300秒
        proxy_connect_timeout 300s;
        proxy_send_timeout    300s;
        proxy_read_timeout    300s;
	}
}`
	// replace
	openDocConf := `	
	location = / {
        # /open-doc/default路径
        rewrite ^ /open-doc/ permanent;
    }`
	note := ``
	if isRobot {
		openDocConf = ``
		note = `#`
	}

	conf := fmt.Sprintf(httpConf, domain, domain, domain, openDocConf, upstream, note)
	if cert != nil {
		conf += fmt.Sprintf(httpsConf, domain, domain, domain, domain, domain, openDocConf, upstream, note)
	}

	files := []domainFile{{dir: confDir, name: domain + ".conf", content: conf, mode: 0644}}
	if cert != nil {
		files = append(files,
			domainFile{dir: certDir, name: domain + ".crt", content: cert.SslCertificate, mode: 0644},
			domainFile{dir: certDir, name: domain + ".key", content: cert.SslCertificateKey, mode: 0600},
		)
	}
	return writeDomainFiles(files)
}

func openDomainDir(path string) (*os.Root, error) {
	// OpenRoot follows symlinks in its own path. Only accept real directories.
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("invalid nginx directory: %s", path)
	}
	return os.OpenRoot(path)
}

func domainFileExists(root *os.Root, name string) (bool, error) {
	info, err := root.Lstat(name)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("invalid nginx file: %s", name)
	}
	return true, nil
}

type domainFile struct {
	dir, name, content string
	mode               os.FileMode
	root               *os.Root
	backup             string
}

func writeDomainFiles(files []domainFile) error {
	// Check every target and its exact backup path before replacing any file.
	stamp := time.Now().Unix()
	for i := range files {
		f := &files[i]
		if err := os.MkdirAll(f.dir, 0755); err != nil {
			return err
		}
		root, err := openDomainDir(f.dir)
		if err != nil {
			return err
		}
		defer root.Close()
		f.root = root
		exists, err := domainFileExists(root, f.name)
		if err != nil {
			return err
		}
		if exists {
			f.backup = fmt.Sprintf("%s.bak%d", f.name, stamp)
			if _, err := domainFileExists(root, f.backup); err != nil {
				return err
			}
		}
	}
	for _, f := range files {
		if f.backup != "" {
			if err := replaceDomainFile(f.root, f.backup, f.content, f.mode); err != nil {
				return err
			}
		}
		if err := replaceDomainFile(f.root, f.name, f.content, f.mode); err != nil {
			return err
		}
	}
	return nil
}

// Replace the directory entry without writing through an existing hard link.
func replaceDomainFile(root *os.Root, name, content string, mode os.FileMode) error {
	tmp := ".domain-" + rand.Text()
	file, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	defer root.Remove(tmp)
	_, writeErr := file.WriteString(content)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return root.Rename(tmp, name)
}

func deleteFile(domain string) error {
	if err := lib_web.ValidateDiyDomain(domain); err != nil {
		return err
	}
	for _, target := range []struct{ dir, suffix string }{
		{confDir, ".conf"}, {certDir, ".crt"}, {certDir, ".key"},
	} {
		root, err := openDomainDir(target.dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		name := domain + target.suffix
		exists, err := domainFileExists(root, name)
		if err == nil && exists {
			err = root.Remove(name)
		}
		root.Close()
		if err != nil {
			return fmt.Errorf("failed to delete %s: %w", name, err)
		}
	}
	return nil
}

func reloadNginx() (string, int, error) {
	// exec ...
	cmd := exec.Command("sudo", "nginx", "-s", "reload")

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	err := cmd.Run()
	if err != nil {
		return out.String(), -1, fmt.Errorf("failed to reload nginx: %w", err)
	}

	code := cmd.ProcessState.ExitCode()

	return out.String(), code, nil
}
