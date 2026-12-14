/**
 * @author  zhaoliang.liang
 * @date  2025/3/15 17:37
 */

package image_tool

import (
	"bytes"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type ImgInfo struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

func fetchPartialImage(url string) ([]byte, error) {
	client := &http.Client{
		Timeout: 3 * time.Second,
	}
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Add("Range", "bytes=0-4095") // 请求前4KB

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func GetImgInfoFromUrl(url string) (*ImgInfo, error) {
	var res ImgInfo
	data, err := fetchPartialImage(url)
	if err != nil {
		return &res, errors.New("error while fetchPartialImage: " + err.Error())
	}
	imgConf, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return &res, errors.New("error while decode file: " + err.Error())
	}
	res.Width = imgConf.Width
	res.Height = imgConf.Height
	return &res, nil
}

func GetImgInfo(filePath string) *ImgInfo {
	file, err := os.Open(filePath)
	if err != nil {
		log.Printf("GetImgInfo:%v\n", err)
		return nil
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			log.Printf("file.CloseError:%v\n", err)
		}
	}(file)

	img, _, err := image.Decode(file)
	if err != nil {
		log.Printf("DecodeImgInfo:%v\n", err)
		return nil
	}
	bounds := img.Bounds()
	width := bounds.Max.X - bounds.Min.X
	height := bounds.Max.Y - bounds.Min.Y

	return &ImgInfo{Width: width, Height: height}
}
