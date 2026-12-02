package httpoperate

type config struct {
	useJson bool
	headers map[string]string
	statusCheck func(int) error
}

type Option func(*config)

func WithJsonFormat() Option {
	return func(c *config) {
		c.useJson = true
	}
}

func WithHeader(k, v string) Option {
	return func(c *config) {
		c.headers[k] = v
	}
}

func WithResponseStatusCheck(f func(int) error) Option {
	return func(c *config) {
		c.statusCheck = f
	}
}