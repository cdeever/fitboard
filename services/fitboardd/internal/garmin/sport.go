package garmin

// Sport is one of the owner's activities (ADR-0008). Garmin has more labels
// than these, and several can be one sport.
type Sport string

const (
	Run        Sport = "run" // outdoors, and not on trails
	TrailRun   Sport = "trail-run"
	Treadmill  Sport = "treadmill"
	Bike       Sport = "bike" // outdoors, and not a mountain bike
	MTB        Sport = "mtb"
	BikeIndoor Sport = "bike-indoor"
	RowIndoor  Sport = "row-indoor"
	Stairs     Sport = "stairs"
	Strength   Sport = "strength"
	JumpRope   Sport = "jump-rope"
	Skating    Sport = "skating"
	PoolSwim   Sport = "pool-swim"
	OpenWater  Sport = "open-water"
	Multisport Sport = "multisport" // the whole; its legs have their own
)

var sports = map[string]Sport{
	"running": Run, "street_running": Run, "track_running": Run, "ultra_run": Run, "obstacle_run": Run,
	"trail_running":     TrailRun,
	"treadmill_running": Treadmill, "indoor_running": Treadmill, "virtual_run": Treadmill,
	"cycling": Bike, "road_biking": Bike, "gravel_cycling": Bike, "cyclocross": Bike, "track_cycling": Bike,
	"recumbent_cycling": Bike, "e_bike_fitness": Bike,
	"mountain_biking": MTB, "downhill_biking": MTB, "enduro_mtb": MTB, "bmx": MTB, "e_bike_mountain": MTB,
	"e_enduro_mtb":   MTB,
	"indoor_cycling": BikeIndoor, "virtual_ride": BikeIndoor,
	"indoor_rowing":     RowIndoor,
	"stair_climbing":    Stairs,
	"strength_training": Strength,
	// Assumed: the owner has not recorded one yet.
	"jump_rope":           JumpRope,
	"inline_skating":      Skating,
	"lap_swimming":        PoolSwim,
	"open_water_swimming": OpenWater,
	multiSport:            Multisport,
}

// Sport is which of the owner's activities this is, or "" for any other.
func (a Activity) Sport() Sport { return sports[a.Type] }
