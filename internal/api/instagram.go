// SPDX-License-Identifier: Apache-2.0

package api

import (
	"bytes"
	"context"
	"net/http"
	"time"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/apigen"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/problem"
)

const (
	cacheWeek    = "public, max-age=604800"
	cacheNothing = "no-store"
)

// ListInstagramPosts lists the posts in the cache. An empty list is never cached, so an outage
// is not remembered for a week.
func (s *Server) ListInstagramPosts(_ context.Context, _ apigen.ListInstagramPostsRequestObject) (apigen.ListInstagramPostsResponseObject, error) {
	cached := s.cache.Posts()
	posts := make([]apigen.InstagramPost, 0, len(cached))
	for _, p := range cached {
		posts = append(posts, apigen.InstagramPost{Id: p.ID, Alt: p.Alt, Permalink: p.Permalink})
	}
	cc := cacheWeek
	if len(posts) == 0 {
		cc = cacheNothing
	}
	return apigen.ListInstagramPosts200JSONResponse{
		Body:    apigen.InstagramPosts{Posts: posts},
		Headers: apigen.ListInstagramPosts200ResponseHeaders{CacheControl: &cc},
	}, nil
}

// imageResponse sends the bytes through http.ServeContent, which answers If-None-Match and ranges.
type imageResponse struct {
	req         *http.Request
	data        []byte
	contentType string
	etag        string
}

// VisitGetInstagramImageResponse implements apigen.GetInstagramImageResponseObject.
func (i imageResponse) VisitGetInstagramImageResponse(w http.ResponseWriter) error {
	h := w.Header()
	h.Set("Content-Type", i.contentType)
	h.Set("ETag", i.etag)
	h.Set("Cache-Control", cacheWeek)
	http.ServeContent(w, i.req, "", time.Time{}, bytes.NewReader(i.data))
	return nil
}

// GetInstagramImage sends the picture of a post.
func (s *Server) GetInstagramImage(ctx context.Context, request apigen.GetInstagramImageRequestObject) (apigen.GetInstagramImageResponseObject, error) {
	p, ok := s.cache.Post(request.Id)
	if !ok {
		return nil, problem.NotFound("")
	}
	return imageResponse{req: requestOf(ctx), data: p.Image, contentType: p.ContentType, etag: p.ETag}, nil
}
