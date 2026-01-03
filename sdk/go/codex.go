package codex

type Codex struct {
	exec    *CodexExec
	options CodexOptions
}

func New(options CodexOptions) (*Codex, error) {
	exec, err := newCodexExec(options.CodexPathOverride, options.Env)
	if err != nil {
		return nil, err
	}
	return &Codex{
		exec:    exec,
		options: options,
	}, nil
}

func (c *Codex) StartThread(options *ThreadOptions) *Thread {
	return newThread(c.exec, c.options, options, "")
}

func (c *Codex) ResumeThread(id string, options *ThreadOptions) *Thread {
	return newThread(c.exec, c.options, options, id)
}
