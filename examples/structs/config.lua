-- Config struct is exposed as `config`.
config.name = "Amity Blight" -- Field names specified with `luaconf` struct tag.
config.age = 15 -- Values assigned here will be written to Go's struct after sourcing this file.
config.overage = config.is_overage(config.age) -- We can also call exposed functions.
config.mysterous_value = 6173

config.my_slice = {
	"I'm",
	"the",
	"very",
	"model",
	"for",
	"a",
	"student",
	"mathematical",
}

local table_key = {
	hello = "world",
}

config.my_map = {
	key = "this is a string key",
	["string"] = "this is also a string key",
	[42] = "integer keys are also supported",
	[true] = "any value can be a key",
	[table_key] = "even tables can be keys (though they are compared by reference)",
}

config.nested = {
	my_favorite_prime_number = 57, -- Nested fields.
}

config.recursive_config = {
	name = config.name,
	age = config.age,
	overage = config.overage,
}
