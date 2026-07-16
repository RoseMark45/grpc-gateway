package runtime

import (
	"io"
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type checkEOFReader struct {
	rc       io.ReadCloser
	readAny  bool
	consumed bool
}

func (c *checkEOFReader) Read(p []byte) (int, error) {
	n, err := c.rc.Read(p)
	if !c.readAny {
		if n > 0 {
			c.readAny = true
		} else if err == io.EOF {
			c.consumed = true
		}
	}
	return n, err
}

func (c *checkEOFReader) Close() error {
	return c.rc.Close()
}

// UnmarshalRequestMarshaler decodes the request body into v using unmarshaler.
func UnmarshalRequestMarshaler(unmarshaler Marshaler, r *http.Request, v interface{}) error {
	var reader io.Reader = r.Body
	var checkReader *checkEOFReader
	if r.ContentLength > 0 {
		checkReader = &checkEOFReader{rc: r.Body}
		reader = checkReader
	}
	err := unmarshaler.NewDecoder(reader).Decode(v)
	if checkReader != nil && checkReader.consumed {
		return status.Errorf(codes.InvalidArgument, "request body is empty or already consumed")
	}
	if err != nil && err != io.EOF {
		return err
	}
	return nil
}
