package config

type Config struct {
    NumSatellites int
    OrbitRadius   float64
    TimeStep      float64
    Duration      float64
    LinkDistance  float64
    RandomSeed    int64
}

// Example: default config
func Default() Config {
    return Config{
        NumSatellites: 10,
        OrbitRadius:   7000,
        TimeStep:      1,
        Duration:      100,
        LinkDistance:  2000,
        RandomSeed:    42,
    }
}
