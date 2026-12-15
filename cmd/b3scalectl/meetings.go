package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/b3scale/b3scale/pkg/bbb"
	"github.com/b3scale/b3scale/pkg/http/auth"
	"github.com/urfave/cli/v2"
)

func (c *Cli) createMeeting(ctx *cli.Context) error {
	return c.createMeetingFor(ctx, ctx.String("frontend"), ctx.String("backend"))
}

func (c *Cli) createMeetingFrontend(ctx *cli.Context) error {
	frontendKey, err := meetingTargetArg(ctx, "frontend", "key")
	if err != nil {
		return err
	}
	return c.createMeetingFor(ctx, frontendKey, "")
}

func (c *Cli) createMeetingBackend(ctx *cli.Context) error {
	backendHost, err := meetingTargetArg(ctx, "backend", "url")
	if err != nil {
		return err
	}
	return c.createMeetingFor(ctx, "", backendHost)
}

func meetingTargetArg(ctx *cli.Context, target, value string) (string, error) {
	if ctx.NArg() != 1 {
		return "", fmt.Errorf("usage: cm %s <%s>", target, value)
	}
	return ctx.Args().First(), nil
}

func (c *Cli) createMeetingFor(
	ctx *cli.Context,
	feKey, backendHost string,
) error {
	name := ctx.String("name")
	if name == "" {
		// We reuse the ref generator
		name = auth.GenerateRef(2)
	}
	if (feKey == "") == (backendHost == "") {
		return fmt.Errorf("specify exactly one of --frontend or --backend")
	}

	client, err := apiClient(ctx)
	if err != nil {
		return err
	}

	// New MeetingID
	meetingID := auth.GenerateNonce(23)

	// Convert bbb params
	params := ctx.StringSlice("param")
	bbbParams := bbb.Params{
		bbb.ParamMeetingID: meetingID,
		bbb.ParamName:      name,
	}

	for _, param := range params {
		tokens := strings.SplitN(param, "=", 2)
		if len(tokens) != 2 {
			return fmt.Errorf("invalid param: %s", param)
		}
		bbbParams[tokens[0]] = tokens[1]
	}

	var backend *bbb.Backend
	if feKey != "" {
		// Get frontend and send the request through b3scale routing.
		state, err := getFrontendByKey(ctx.Context, client, feKey)
		if err != nil {
			return err
		}
		if state == nil {
			return fmt.Errorf("frontend not found")
		}

		backend = &bbb.Backend{
			Host:   ctx.String("api") + "/bbb/" + feKey,
			Secret: state.Frontend.Secret,
		}
	} else {
		if !strings.HasPrefix(backendHost, "http://") && !strings.HasPrefix(backendHost, "https://") {
			return fmt.Errorf("backend host should start with http:// or https://")
		}
		if !strings.HasSuffix(backendHost, "/") {
			backendHost += "/"
		}
		state, err := getBackendByHost(ctx.Context, client, backendHost)
		if err != nil {
			return err
		}
		if state == nil {
			return fmt.Errorf("backend not found")
		}
		backend = state.Backend
		fmt.Fprintln(os.Stderr, "Direct backend test: this meeting will not be tracked by b3scale.")
	}
	request := bbb.CreateRequest(bbbParams, nil).WithBackend(backend)

	fmt.Println("Creating Meeting:", name, "(", meetingID, ")")

	bc := bbb.NewClient()
	res, err := bc.Do(ctx.Context, request)
	if err != nil {
		return err
	}

	createRes := res.(*bbb.CreateResponse)
	if createRes.Meeting == nil {
		return fmt.Errorf("meeting was not created on server")
	}

	if !res.IsSuccess() {
		return fmt.Errorf("meeting was not created on server")
	}

	fmt.Println("Meeting created:", createRes)

	attendeeName := auth.GenerateRef(2)
	fmt.Println("Joining Meeting as:", attendeeName)
	joinReq := bbb.JoinRequest(bbb.Params{
		bbb.ParamMeetingID: meetingID,
		"fullName":         attendeeName,
		"role":             "MODERATOR",
	}).WithBackend(backend)
	res, err = bc.Do(ctx.Context, joinReq)
	if err != nil {
		return err
	}
	fmt.Println("Joined Meeting:", meetingID)

	joinRes := res.(*bbb.JoinResponse)
	headers := joinRes.Header()

	fmt.Println("URL:", headers.Get("Location"))

	return nil
}
