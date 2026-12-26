package cli

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/andreasphil/one/util"
	"github.com/andreasphil/one/web"
)

type webArgs struct {
	input string
	port  string
}

func serve(args webArgs, _ io.Writer, stderr io.Writer) error {
	provider, err := newFileNotesProvider(args.input, stderr)
	if err != nil {
		return fmt.Errorf("failed to read notes from %v, %v", args.input, err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	attachments, closeAttachments := openAttachments(args.input, stderr)
	defer closeAttachments()

	router := web.NewRouter(web.RouterArgs{
		Notes:       provider,
		Config:      newFileConfigProvider(args.input, stderr),
		Attachments: attachments,
		Errors:      stderr,
	})

	server := &http.Server{
		Addr:    fmt.Sprintf("localhost:%v", args.port),
		Handler: router,
	}

	errChan := make(chan error, 1)

	go func() {
		util.Infof(stderr, "serving at http://localhost:%v", args.port)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- fmt.Errorf("server exited with an error: %v", err)
		}
	}()

	select {
	case <-ctx.Done():
		server.Shutdown(ctx)
	case err := <-errChan:
		return err
	}

	fmt.Fprintln(stderr)
	util.Infof(stderr, "bye :)")

	return nil
}

func openAttachments(input string, logw io.Writer) (fs.FS, func()) {
	dir := filepath.Join(filepath.Dir(input), "attachments")

	root, err := os.OpenRoot(dir)
	if err != nil {
		util.Debugf(logw, "not serving attachments from %v: %v", dir, err)
		return nil, func() {}
	}

	util.Infof(logw, "serving attachments from %v", dir)

	return root.FS(), func() { root.Close() }
}
