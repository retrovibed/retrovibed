package uuidx

// FirstNonBoundary returns the first uuid that is not a boundary value (Nil or Max),
// or the zero value if every uuid is a boundary.
func FirstNonBoundary[V T](uids ...V) V {
	for _, uid := range uids {
		if !IsMinMax(uid) {
			return uid
		}
	}

	return V{}
}
