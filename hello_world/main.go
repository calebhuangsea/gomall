package main

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

func main() {
	// create a default hertz server instance
	h := server.Default()
	// register a GET handler for path "/hello"
	h.GET("/hello", func(c context.Context, ctx *app.RequestContext) {
		ctx.Data(consts.StatusOK, consts.MIMETextPlain, []byte("hello world!"))
	})
	// start the server
	h.Spin()
}
