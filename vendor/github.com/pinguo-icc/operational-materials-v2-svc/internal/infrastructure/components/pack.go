package components

import (
	"archive/zip"
	"context"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/pinguo-icc/go-base/v2/uploader"

	"github.com/pinguo-icc/operational-materials-v2-svc/internal/infrastructure/conf"
)

const downloadTimeout = 10 * time.Minute

func NewPack(conf *conf.PackConf, logger log.Logger) *Pack {
	return &Pack{
		Dir:       conf.Dir,
		logHelper: log.NewHelper(logger),
	}
}

var unzipIgnoreFiles = []string{
	"__MACOSX",
	".DS_Store",
}

type PackInfoContent struct {
	Body     []byte
	Filename string
}

type PackInfo struct {
	ID        string
	TypeID    string
	Local     map[string]*uploader.ParseResult // 本地化字段文件
	Base      map[string]*uploader.ParseResult // 基础字段文件
	List      []*uploader.ParseResult          // 去掉code文件
	Info      map[string]interface{}           // 非文件的字段内容
	IgnoreDir bool                             // 是否忽略字段名文件夹
	Contents  []*PackInfoContent               // 生成文件内容
}

type Pack struct {
	Dir       string
	logHelper *log.Helper
}

func (p *Pack) Gen(ctx context.Context, baseDirName string, list []*PackInfo, containPackPath bool) (zipFile string, err error) {
	baseDir := p.Dir + "/" + baseDirName
	p.logHelper.WithContext(ctx).Info("pack.Gen.baseDir", baseDir)
	for _, tmpInfo := range list {
		err = p.DownloadAndUnPack(ctx, baseDir, tmpInfo)
		if err != nil {
			return "", err
		}
	}

	zipFile = baseDir + ".zip"

	return zipFile, p.Zip(ctx, baseDir, zipFile, containPackPath)
}

func (p *Pack) DownloadAndUnPack(ctx context.Context, baseDir string, info *PackInfo) error {
	destDir := baseDir
	if !info.IgnoreDir {
		destDir += "/" + info.ID
	}

	if err := p.mkdir(destDir); err != nil {
		return err
	}
	p.logHelper.WithContext(ctx).Info("pack.DownloadAndUnPack.destDir:", destDir)
	dAndU := func(code, path, url string) error {
		codeDir := destDir
		if code != "" {
			codeDir += "/" + code
		}

		if err := p.mkdir(codeDir); err != nil {
			return err
		}

		fileName := filepath.Base(path)
		filePathName := codeDir + "/" + fileName
		if err := p.Download(ctx, filePathName, url); err != nil {
			return err
		}

		ext := filepath.Ext(fileName)
		if strings.ToLower(ext) != ".zip" {
			return nil
		}

		// unzipDir := codeDir + "/" + strings.Replace(fileName, ext, "", 1)
		defer os.Remove(filePathName)

		return p.UnZip(codeDir, filePathName, info.TypeID)
	}

	for code, v := range info.Base {
		if err := dAndU(code, v.Path, v.Url); err != nil {
			return err
		}

	}

	for code, v := range info.Local {
		if err := dAndU(code, v.Path, v.Url); err != nil {
			return err
		}

	}

	for _, v := range info.List {
		if err := dAndU("", v.Path, v.Url); err != nil {
			return err
		}
	}

	for _, v := range info.Contents {
		err := func(content *PackInfoContent) error {
			filename := destDir + "/" + content.Filename
			if fileInfo, err := os.Stat(filename); err == nil && fileInfo != nil {
				os.Remove(filename)
			}

			f, err := os.OpenFile(filename, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0666)
			if err != nil {
				return err
			}

			defer f.Close()

			_, wErr := f.Write(content.Body)

			return wErr
		}(v)

		if err != nil {
			return err
		}

	}

	return nil
}

func (p *Pack) Download(ctx context.Context, filename, url string) error {
	p.logHelper.WithContext(ctx).Info("pack.Download.url:", url, " filename:", filename)
	if fileInfo, err := os.Stat(filename); err == nil && fileInfo != nil {
		os.Remove(filename)
	}

	f, err := os.OpenFile(filepath.Clean(filename), os.O_CREATE|os.O_APPEND|os.O_RDWR, 775)
	if err != nil {
		p.logHelper.WithContext(ctx).Warnf("Pack.Download.OpenFile %s err:%s", filename, err.Error())
		return err
	}

	defer f.Close()

	client := http.Client{
		Timeout: downloadTimeout,
	}

	resp, err := client.Get(url)
	if err != nil {
		p.logHelper.WithContext(ctx).Warnf("Pack.Download.client.Get %s err:%s", url, err.Error())
		return err
	}

	defer resp.Body.Close()

	_, err = io.Copy(f, resp.Body)
	if err != nil {
		p.logHelper.WithContext(ctx).Warnf("Pack.Download.io.Copy %s err:%s", filename, err.Error())
	}

	return err
}

func (p *Pack) mkdir(dir string) error {
	dir = filepath.Clean(dir)
	_, err := os.Stat(dir)

	if err != nil && os.IsNotExist(err) {
		return os.MkdirAll(dir, os.ModePerm)
	}
	return nil
}

func (p *Pack) Zip(ctx context.Context, srcDir, destFile string, containPackPath bool) error {
	p.logHelper.WithContext(ctx).Info("pack.Zip srcDir:", srcDir, " destFile", destFile)
	zipFile, err := os.Create(destFile)
	if err != nil {
		p.logHelper.WithContext(ctx).Errorf("Pack.Zip.os.Create %s err:%s", zipFile, err.Error())
		return err
	}
	defer zipFile.Close()

	archive := zip.NewWriter(zipFile)
	defer archive.Close()
	defer os.RemoveAll(srcDir)

	rDir := filepath.Dir(srcDir)
	// 不包含打包文件夹
	if !containPackPath {
		rDir = srcDir
	}

	rDir = filepath.Clean(rDir)
	filepath.WalkDir(srcDir, func(path string, info fs.DirEntry, err error) error {
		if err != nil {
			p.logHelper.WithContext(ctx).Errorf("Pack.Zip.filepath.WalkDir %s err:%s", path, err.Error())
			return err
		}
		fInfo, err := info.Info()
		if err != nil {
			return err
		}

		header, err := zip.FileInfoHeader(fInfo)
		if err != nil {
			return err
		}

		header.Name = path
		header.Name = strings.Replace(header.Name, rDir, "", 1)
		header.Name = filepath.Clean(header.Name)
		header.Name = strings.TrimPrefix(header.Name, "/")
		if info.IsDir() {
			header.Name += "/"
		} else {
			header.Method = zip.Deflate
		}

		writer, err := archive.CreateHeader(header)
		if err != nil {
			return err
		}

		if !info.IsDir() {
			file, err := os.Open(path)
			if err != nil {
				p.logHelper.WithContext(ctx).Errorf("Pack.Zip.os.Open %s err:%s", path, err.Error())
				return err
			}
			defer file.Close()
			if _, err := io.Copy(writer, file); err != nil {
				p.logHelper.WithContext(ctx).Errorf("Pack.Zip.io.Copy %s err:%s", file, err.Error())
				return err
			}

		}
		return nil
	})

	return err
}

func (p *Pack) UnZip(unzipDir string, zipFile string, typeID string) error {
	r, err := zip.OpenReader(zipFile)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, f := range r.File {
		err := func() error {
			rc, err := f.Open()
			if err != nil {
				return err
			}

			defer rc.Close()

			for _, iF := range unzipIgnoreFiles {
				if strings.Index(f.Name, iF) >= 0 {
					return nil
				}
			}

			if strings.Index(f.Name, ".DS_Store") >= 0 {
				return nil
			}

			fileName := f.Name
			if typeID == "unityFont" {
				suffix := []string{"json", "zip", "png", "jpg", "jpeg", "bmp"}
				ext := filepath.Ext(fileName)
				if !InSlice[string](suffix, strings.TrimPrefix(ext, ".")) {
					fileName = url.QueryEscape("font_" + fileName)
				}
			}

			filename := unzipDir + "/" + fileName

			if f.FileInfo().IsDir() {
				p.mkdir(filename)
				return nil
			} else {
				p.mkdir(filepath.Dir(filename))
			}

			if fileInfo, err := os.Stat(filename); err == nil && fileInfo != nil {
				os.Remove(filename)
			}

			file, err := os.OpenFile(filename, os.O_CREATE|os.O_APPEND|os.O_RDWR, 775)
			if err != nil {
				p.logHelper.Errorf("Pack.UnZip.os.OpenFile %s err:%s", filename, err.Error())
				return err
			}

			defer file.Close()

			_, err = io.CopyN(file, rc, int64(f.UncompressedSize64))
			if err != nil {
				p.logHelper.Errorf("Pack.UnZip.io.CopyN %s err:%s", file, err.Error())
			}

			return err
		}()

		if err != nil {
			return err
		}

	}

	return nil
}
