package testutil

// NoError adapts a constructor that cannot fail, such as
// heartbeat.NewRequest, to the shape of one that can: it returns the
// message and a nil error.
func NoError[F, M any](build func(F) M) func(F) (M, error) {
	return func(fields F) (M, error) {
		return build(fields), nil
	}
}

// Build returns a function that builds a message from the fields that
// fields returns, and returns the error of build.
func Build[F, M any](fields func() F, build func(F) (M, error)) func() error {
	return func() error {
		_, err := build(fields())

		return err
	}
}
