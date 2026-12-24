package main

// Browser windows always stay on their original server.
type librarySwitcher struct{}

func (x *screen) initialConnection() { x.start() }
func (x *screen) accountLabel()      { note(x.data.Account) }
func (x *screen) connectionButton()  {}
func (x *screen) connections()       {}
