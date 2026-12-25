package detect

// QueryFilterCore holds detections and the detector factory for one driver.
type QueryFilterCore struct {
	host            Host
	defaultDetect   []string
	injected        []string
	detections      []string
	dbFactory       DetectionDbFactory
	eloquentFactory DetectionEloquentFactory
	mainName        string
	isDB            bool
}

func NewQueryFilterCore(host Host, db bool) *QueryFilterCore {
	core := &QueryFilterCore{
		host:          host,
		defaultDetect: DefaultDetections(),
		isDB:          db,
	}
	if db {
		core.mainName = "DbBuilder"
	} else {
		core.mainName = "EloquentBuilder"
	}
	core.reload()
	return core
}

func (c *QueryFilterCore) Name() string { return c.mainName }

func (c *QueryFilterCore) DefaultDetect() []string {
	return append([]string{}, c.defaultDetect...)
}

func (c *QueryFilterCore) Detections() []string {
	return append([]string{}, c.detections...)
}

func (c *QueryFilterCore) InjectedDetections() []string {
	return append([]string{}, c.injected...)
}

func (c *QueryFilterCore) DbFactory() DetectionDbFactory { return c.dbFactory }

func (c *QueryFilterCore) EloquentFactory() DetectionEloquentFactory { return c.eloquentFactory }

func (c *QueryFilterCore) SetInjectedDetections(injected []string) {
	if c.host != nil && !c.host.CustomDetectionEnabled() {
		return
	}
	c.injected = append([]string{}, injected...)
}

func (c *QueryFilterCore) UnsetDetection(blacklist []string) {
	if len(blacklist) == 0 {
		return
	}
	remove := map[string]bool{}
	for _, item := range blacklist {
		remove[conditionNS+item] = true
	}
	kept := []string{}
	for _, item := range c.defaultDetect {
		if !remove[item] && !remove[conditionNS+item] {
			kept = append(kept, item)
		}
	}
	c.defaultDetect = kept
}

func (c *QueryFilterCore) ReloadDetectionInjected() { c.reload() }

func (c *QueryFilterCore) SetDetectionsInjected(injected []string) {
	if len(injected) == 0 {
		return
	}
	c.SetInjectedDetections(injected)
	c.reload()
}

func (c *QueryFilterCore) SetDetectionsDbInjected(injected []string) {
	if len(injected) == 0 {
		return
	}
	c.SetInjectedDetections(injected)
	c.reload()
}

func (c *QueryFilterCore) reload() {
	detections := append([]string{}, c.defaultDetect...)
	if len(c.injected) > 0 {
		detections = append(append([]string{}, c.injected...), c.defaultDetect...)
	}
	c.detections = detections
	if c.isDB {
		c.dbFactory = NewDetectionDbFactory(detections).WithHost(c.host)
	} else {
		c.eloquentFactory = NewDetectionEloquentFactory(detections).WithHost(c.host)
		if c.host != nil {
			c.eloquentFactory = c.eloquentFactory.WithCustomSign(c.host.CustomMethodSign())
		}
	}
}

// QueryFilterCoreFactory builds DB and Eloquent cores.
type QueryFilterCoreFactory struct {
	host Host
}

func NewQueryFilterCoreFactory(host Host) QueryFilterCoreFactory {
	return QueryFilterCoreFactory{host: host}
}

func (f QueryFilterCoreFactory) CreateEloquent() *QueryFilterCore {
	return NewQueryFilterCore(f.host, false)
}

func (f QueryFilterCoreFactory) CreateDB() *QueryFilterCore {
	return NewQueryFilterCore(f.host, true)
}
