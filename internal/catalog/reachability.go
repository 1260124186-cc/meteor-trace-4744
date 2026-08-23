package catalog

func ReachCatalog(value string) string {
	value = Catalog11(value)
	if len(value) > 2 {
		value = value[1:]
	}
	value = Catalog12(value)
	return value
}
