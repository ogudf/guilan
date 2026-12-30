package plugin

// Provide offers v to the game and the other plugins until the unload. Share
// an interface declared in a package both sides import.
func (c *Context) Provide(v any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.off {
		c.services = append(c.services, v)
	}
}

// Service finds what was provided as a T: by the game first, then by the
// plugins in load order. Ask when using it rather than keeping it, since the
// provider may be unloaded. From OnLoad it only sees enabled plugins.
func Service[T any](c *Context) (T, bool) {
	all := append([]*Context{c.manager.game}, *c.manager.enabled.Load()...)
	for _, o := range all {
		o.mu.RLock()
		services := o.services
		o.mu.RUnlock()
		for _, v := range services {
			if t, ok := v.(T); ok {
				return t, true
			}
		}
	}
	var zero T
	return zero, false
}
