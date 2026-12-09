package tankerkoenig_client

import (
	"fmt"
	"strings"
)

type (
	CommonResponse struct {
		Status  string `json:"status"`
		Ok      bool   `json:"ok"`
		Message string `json:"message"`
		License string `json:"license"`
	}
)

func (response *CommonResponse) Error() error {
	if strings.EqualFold(response.Status, "error") {
		return fmt.Errorf("got error response: %s", response.Message)
	}

	if !response.Ok {
		return fmt.Errorf("got non-OK response: %s", response.Message)
	}

	return nil
}
