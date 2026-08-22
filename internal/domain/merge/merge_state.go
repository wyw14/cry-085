package merge

func (r *Request) AddCheck(name string, passed bool, details string, at int64) error {
	if r.State != Reviewing && r.State != Approved {
		return ErrMergeTransition
	}
	if r.Checks == nil {
		r.Checks = make(map[string]Check)
	}
	r.Checks[name] = Check{Name: name, Passed: passed, Details: details, At: timeFromUnix(at)}
	r.Version++
	if r.ReadyToMerge() {
		r.State = Approved
	}
	return nil
}

func (r *Request) Merge() error {
	if !r.ReadyToMerge() {
		return ErrMergeTransition
	}
	r.State = Merged
	r.Version++
	return nil
}

func (r *Request) Close() error {
	if r.State != Open && r.State != Reviewing && r.State != Approved {
		return ErrMergeTransition
	}
	r.State = Closed
	r.Version++
	return nil
}
