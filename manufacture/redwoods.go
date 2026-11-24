package manufacture

// Redwood and sequoia share the whorled construction; their dimensions,
// branch habit, foliage and appearance come from conifer-profiles.yaml.
func redwoodRow() conifer { return defaultConiferRow("coast-redwood") }
func sequoiaRow() conifer { return defaultConiferRow("giant-sequoia") }
