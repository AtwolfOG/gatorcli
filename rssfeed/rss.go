package rssfeed

import (
	"context"
	"encoding/xml"
	"io"
	"net/http"
)

func FetchFeed(ctx context.Context, feedUrl string)( *RSSFeed, error){
	req, err := http.NewRequestWithContext(ctx,"GET", feedUrl, nil)
	if err != nil{
		return &RSSFeed{},err
	}
	req.Header.Set("User-Agent", "gator")
	client := http.Client{}
	res, err := client.Do(req)
	if err != nil{
		return &RSSFeed{}, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil{
		return &RSSFeed{}, err
	}
	var result RSSFeed
	if err = xml.Unmarshal(data, &result); err != nil{
		return &RSSFeed{}, err
	}
	return &result, nil
}