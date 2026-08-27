package domain

type Asset struct {
	ID                  string
	Zone                string
	Critical            bool
	PreferredTechnician string
}

func KnownAssets() map[string]Asset {
	return map[string]Asset{"air-handler-7": {ID: "air-handler-7", Zone: "north", Critical: true, PreferredTechnician: "mira"}, "pump-4": {ID: "pump-4", Zone: "west", Critical: false, PreferredTechnician: "jin"}, "generator-2": {ID: "generator-2", Zone: "south", Critical: true, PreferredTechnician: "lee"}}
}
func LookupAsset(id string) (Asset, bool) { asset, ok := KnownAssets()[id]; return asset, ok }
