package savefile

// IngredientFormID maps a plugin-local FormID to an ingredient name.
type IngredientFormID struct {
	Plugin  string // e.g. "Skyrim.esm", "Dawnguard.esm"
	LocalID uint32 // Lower 24 bits of FormID within the plugin
	Name    string
}

// AllIngredientFormIDs contains FormIDs for all 111 alchemy ingredients
// across the base game and official DLCs.
//
// Sources: UESP wiki (en.uesp.net/wiki/Skyrim:Ingredients),
// Creation Kit, and Skyrim SE ESM data.
var AllIngredientFormIDs = []IngredientFormID{
	// =========================================================================
	// Skyrim.esm — 93 base-game ingredients
	// =========================================================================
	{"Skyrim.esm", 0x00106E1B, "Abecean Longfin"},
	{"Skyrim.esm", 0x0006BC02, "Bear Claws"},
	{"Skyrim.esm", 0x000A9195, "Bee"},
	{"Skyrim.esm", 0x000A9191, "Beehive Husk"},
	{"Skyrim.esm", 0x000FBC3C, "Berit's Ashes"},
	{"Skyrim.esm", 0x0004DA20, "Bleeding Crown"},
	{"Skyrim.esm", 0x0004DA25, "Blisterwort"},
	{"Skyrim.esm", 0x000727DE, "Blue Butterfly Wing"},
	{"Skyrim.esm", 0x000E4F0C, "Blue Dartwing"},
	{"Skyrim.esm", 0x00077E1C, "Blue Mountain Flower"},
	{"Skyrim.esm", 0x00034CDD, "Bone Meal"},
	{"Skyrim.esm", 0x0003AD61, "Briar Heart"},
	{"Skyrim.esm", 0x000727E0, "Butterfly Wing"},
	{"Skyrim.esm", 0x0006ABCB, "Canis Root"},
	{"Skyrim.esm", 0x00052695, "Charred Skeever Hide"},
	{"Skyrim.esm", 0x0003AD56, "Chaurus Eggs"},
	{"Skyrim.esm", 0x00023D77, "Chicken's Egg"},
	{"Skyrim.esm", 0x000B2183, "Creep Cluster"},
	{"Skyrim.esm", 0x000B701A, "Crimson Nirnroot"},
	{"Skyrim.esm", 0x00106E19, "Cyrodilic Spadetail"},
	{"Skyrim.esm", 0x0003AD5B, "Daedra Heart"},
	{"Skyrim.esm", 0x000516C8, "Deathbell"},
	{"Skyrim.esm", 0x000889A2, "Dragon's Tongue"},
	{"Skyrim.esm", 0x000F11C0, "Dwarven Oil"},
	{"Skyrim.esm", 0x0003AD63, "Ectoplasm"},
	{"Skyrim.esm", 0x00034D31, "Elves Ear"},
	{"Skyrim.esm", 0x0006BC07, "Eye of Sabre Cat"},
	{"Skyrim.esm", 0x0003AD5D, "Falmer Ear"},
	{"Skyrim.esm", 0x0003AD5E, "Fire Salts"},
	{"Skyrim.esm", 0x0004DA00, "Fly Amanita"},
	{"Skyrim.esm", 0x00034D32, "Frost Mirriam"},
	{"Skyrim.esm", 0x0003AD5F, "Frost Salts"},
	{"Skyrim.esm", 0x00034D22, "Garlic"},
	{"Skyrim.esm", 0x0007E8C1, "Giant Lichen"},
	{"Skyrim.esm", 0x0003AD64, "Giant's Toe"},
	{"Skyrim.esm", 0x0003AD73, "Glow Dust"},
	{"Skyrim.esm", 0x0007EE01, "Glowing Mushroom"},
	{"Skyrim.esm", 0x00083E64, "Grass Pod"},
	{"Skyrim.esm", 0x0006B689, "Hagraven Claw"},
	{"Skyrim.esm", 0x0003AD66, "Hagraven Feathers"},
	{"Skyrim.esm", 0x00057F91, "Hanging Moss"},
	{"Skyrim.esm", 0x000E7EBC, "Hawk Beak"},
	{"Skyrim.esm", 0x000E7ED0, "Hawk Feathers"},
	{"Skyrim.esm", 0x00106E18, "Histcarp"},
	{"Skyrim.esm", 0x000B08C5, "Honeycomb"},
	{"Skyrim.esm", 0x001016B3, "Human Flesh"},
	{"Skyrim.esm", 0x000B18CD, "Human Heart"},
	{"Skyrim.esm", 0x0003AD6A, "Ice Wraith Teeth"},
	{"Skyrim.esm", 0x0004DA23, "Imp Stool"},
	{"Skyrim.esm", 0x000E6DF5, "Jarrin Root"},
	{"Skyrim.esm", 0x0006AC4A, "Jazbay Grapes"},
	{"Skyrim.esm", 0x0005076E, "Juniper Berries"},
	{"Skyrim.esm", 0x0006BC0A, "Large Antlers"},
	{"Skyrim.esm", 0x00045C28, "Lavender"},
	{"Skyrim.esm", 0x000727DF, "Luna Moth Wing"},
	{"Skyrim.esm", 0x000D8E3F, "Moon Sugar"},
	{"Skyrim.esm", 0x000EC870, "Mora Tapinella"},
	{"Skyrim.esm", 0x0006BC00, "Mudcrab Chitin"},
	{"Skyrim.esm", 0x0004DA24, "Namira's Rot"},
	{"Skyrim.esm", 0x0002F44C, "Nightshade"},
	{"Skyrim.esm", 0x00059B86, "Nirnroot"},
	{"Skyrim.esm", 0x0007EDF5, "Nordic Barnacle"},
	{"Skyrim.esm", 0x000BB956, "Orange Dartwing"},
	{"Skyrim.esm", 0x000854FE, "Pearl"},
	{"Skyrim.esm", 0x00023D6F, "Pine Thrush Egg"},
	{"Skyrim.esm", 0x0006BC10, "Powdered Mammoth Tusk"},
	{"Skyrim.esm", 0x00077E1E, "Purple Mountain Flower"},
	{"Skyrim.esm", 0x00077E1D, "Red Mountain Flower"},
	{"Skyrim.esm", 0x00106E1A, "River Betty"},
	{"Skyrim.esm", 0x0007E8C8, "Rock Warbler Egg"},
	{"Skyrim.esm", 0x0006BC04, "Sabre Cat Tooth"},
	{"Skyrim.esm", 0x00034CDF, "Salt Pile"},
	{"Skyrim.esm", 0x0006F950, "Scaly Pholiota"},
	{"Skyrim.esm", 0x00106E1C, "Silverside Perch"},
	{"Skyrim.esm", 0x0003AD6F, "Skeever Tail"},
	{"Skyrim.esm", 0x0007E8C5, "Slaughterfish Egg"},
	{"Skyrim.esm", 0x0003AD70, "Slaughterfish Scales"},
	{"Skyrim.esm", 0x0006BC0B, "Small Antlers"},
	{"Skyrim.esm", 0x00085500, "Small Pearl"},
	{"Skyrim.esm", 0x0001B3BD, "Snowberries"},
	{"Skyrim.esm", 0x0009151B, "Spider Egg"},
	{"Skyrim.esm", 0x00063B5F, "Spriggan Sap"},
	{"Skyrim.esm", 0x0007E8B7, "Swamp Fungal Pod"},
	{"Skyrim.esm", 0x0003AD71, "Taproot"},
	{"Skyrim.esm", 0x000134AA, "Thistle Branch"},
	{"Skyrim.esm", 0x0004DA73, "Torchbug Thorax"},
	{"Skyrim.esm", 0x0003AD72, "Troll Fat"},
	{"Skyrim.esm", 0x0003F7F8, "Tundra Cotton"},
	{"Skyrim.esm", 0x0003AD76, "Vampire Dust"},
	{"Skyrim.esm", 0x0003AD60, "Void Salts"},
	{"Skyrim.esm", 0x0004B0BA, "Wheat"},
	{"Skyrim.esm", 0x0004DA22, "White Cap"},
	{"Skyrim.esm", 0x0006BC0E, "Wisp Wrappings"},

	// =========================================================================
	// Dawnguard.esm — 5 ingredients
	// =========================================================================
	{"Dawnguard.esm", 0x0059BA, "Ancestor Moth Wing"},
	{"Dawnguard.esm", 0x0183B7, "Chaurus Hunter Antennae"},
	{"Dawnguard.esm", 0x00B097, "Gleamblossom"},
	{"Dawnguard.esm", 0x0185FB, "Poison Bloom"},
	{"Dawnguard.esm", 0x002A78, "Yellow Mountain Flower"},

	// =========================================================================
	// Dragonborn.esm — 11 ingredients
	// =========================================================================
	{"Dragonborn.esm", 0x01CD74, "Ash Creep Cluster"},
	{"Dragonborn.esm", 0x01CD71, "Ash Hopper Jelly"},
	{"Dragonborn.esm", 0x016E26, "Ashen Grass Pod"},
	{"Dragonborn.esm", 0x01CD6F, "Boar Tusk"},
	{"Dragonborn.esm", 0x01CD6E, "Burnt Spriggan Wood"},
	{"Dragonborn.esm", 0x01FF75, "Emperor Parasol Moss"},
	{"Dragonborn.esm", 0x03CD8E, "Felsaad Tern Feathers"},
	{"Dragonborn.esm", 0x01CD72, "Netch Jelly"},
	{"Dragonborn.esm", 0x017E97, "Scathecraw"},
	{"Dragonborn.esm", 0x01CD6D, "Spawn Ash"},
	{"Dragonborn.esm", 0x017008, "Trama Root"},

	// =========================================================================
	// HearthFires.esm — 2 ingredients
	// =========================================================================
	{"HearthFires.esm", 0x00F1CC, "Hawk's Egg"},
	{"HearthFires.esm", 0x003545, "Salmon Roe"},
}
