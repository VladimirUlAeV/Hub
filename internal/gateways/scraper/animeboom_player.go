package scraper

import (
	"Hub/internal/gateways"
	"context"
	"encoding/json"
	"net/http"

	"github.com/PuerkitoBio/goquery"
)

type aniboomParams struct {
	HLS          string `json:"hls"`
	DASH         string `json:"dash"`
	QualityVideo int    `json:"qualityVideo"`
}

type aniboomStream struct {
	Src  string `json:"src"`
	Type string `json:"type"`
}

func ABoomPlayerVideoThread(Url string, refer string, c *http.Client, ctx context.Context)(string, error){
	r, err := gateways.NewBasicRequst(ctx, Url)
	if err != nil{
		return "", err
	}
	r.Header.Set("referer", refer)
	r.Header.Set("sec-ch-ua", `"Not-A.Brand";v="99", "Google Chrome";v="157", "Chromium";v="157"`)
	
	res, err := c.Do(r)
	if err != nil{
		return "", err
	}
	defer res.Body.Close()
	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil{
		return "", err
	}
	rawParams, exists := doc.Find("video#video").First().Attr("data-parameters")
	if !exists {
		return "", gateways.NotFound
	}

	var params aniboomParams
	if err := json.Unmarshal([]byte(rawParams), &params); err != nil {
		return "", err
	}

	var stream aniboomStream
	if err := json.Unmarshal([]byte(params.HLS), &stream); err != nil {
		return "", err
	}
	
	return stream.Src, nil
}