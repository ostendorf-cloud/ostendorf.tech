// SPDX-License-Identifier: Apache-2.0

package api

import (
	"context"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/apigen"
)

// GetOperator returns the configured facts of the operator.
func (s *Server) GetOperator(_ context.Context, _ apigen.GetOperatorRequestObject) (apigen.GetOperatorResponseObject, error) {
	op := s.cfg.Operator
	body := apigen.Operator{Name: op.Name, City: op.City, Email: op.Email}
	if op.Phone != "" {
		body.Phone = &op.Phone
	}
	cc := "public, max-age=300"
	return apigen.GetOperator200JSONResponse{Body: body, Headers: apigen.GetOperator200ResponseHeaders{CacheControl: &cc}}, nil
}
