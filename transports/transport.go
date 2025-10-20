package transports

import (
	"context"

	. "github.com/OtchereDev/gokit-tut/services"
	"github.com/go-kit/kit/endpoint"
)

func MakeUppercaseEndpoint(svc StringService) endpoint.Endpoint {
	return func(_ context.Context, request interface{}) (interface{}, error) {
		req := request.(UppercaseRequest)
		v, err := svc.Uppercase(req.S)
		if err != nil {
			return UppercaseResponse{V: v, Err: err.Error()}, nil
		}
		return UppercaseResponse{V: v, Err: ""}, nil
	}
}

func MakeCountEndpoint(svc StringService) endpoint.Endpoint {
	return func(_ context.Context, request interface{}) (interface{}, error) {
		req := request.(CountRequest)
		v := svc.Count(req.S)
		return CountResponse{V: v}, nil
	}
}
