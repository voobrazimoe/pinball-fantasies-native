package media

// Verified offsets into the original releases. No sample bytes are
// stored here. The expected digests come from the corresponding DOS
// MOD sample regions and are checked after reading each bank.
// ADF block 0 means uncompressed data. Other ADF blocks start at PP20.
// On CD32 the block is an ISO extent LBA in the first raw data track.
type region struct {
	role                string
	block, offset, size int
	sha                 string
}

var dreamsIntro = []region{
	{"INTRO", 0, 119060, 167972, "d8e30e2f4afc72fe4a637ac8bd1f7bb67af67ffbcd25b1078d75941659d7a493"},
	{"SELECT", 339454, 15344, 42704, "4fe0516c7fa1a08965971901fbdcd4ef4eb4ad7190377ec1b26dd8dc4960e841"},
}
var dreamsTables = []region{
	{"LEVEL1", 1182, 59216, 143660, "ff8c4242f170c6cd6a016d4326594f91b56fe5ffa17f3b6b3b40e38377ec61bd"},
	{"LEVEL2", 234840, 65974, 85928, "1f59c360e24dca436ea1943942ebe09c7742dde3d0faec9698b2038d5adfbd35"},
	{"LEVEL3", 439006, 56048, 101532, "fbd4eb6180666cdba016db981d851c1d6ec535669f66a79f8d90803a3eb30834"},
	{"LEVEL4", 657896, 65906, 85180, "4b4d993764ecdc1dccbd169bd6ba3f035ab6c3ff30b7a43a41de36a8395a6b8d"},
}
var fantasiesCD = []region{
	{"INTRO", 28, 30256, 189320, "b4af9a5205b11c448af15acc600ae0844be4bebcc23e015977fa3c25de47e67b"},
	{"MOD2", 340, 11622, 43046, "44512bc24fc803a9df701e71701281b760167c7d86e891b2048d1e733fe2c567"},
	{"TABLE1", 371, 660976, 144140, "111ef105064cfc09f0720d599f0a06659e0b4ed2e0e5316528d3d5ff30eff124"},
	{"TABLE2", 765, 664372, 145292, "703de8ea3d77a0abaa5c380dee33adb1779a49e964f15290d02c36974f42a0df"},
	{"TABLE3", 1161, 642744, 153048, "681a44f769c157c118a032323d87a603072f7a6a82b9dd2df5777afc7fe3bcd7"},
	{"TABLE4", 1550, 600008, 149798, "b1fd8df3f9825fa95276e33b02d8c53e6faab289b5d05e81297a35f0080d05da"},
}

// The preserved IPFs decode to a stream of custom game tracks. The
// packed blocks are edition-specific even where the sample banks agree.
var dreamsIPFIntro = []region{
	{"INTRO", 0, 117764, 167972, dreamsIntro[0].sha},
	{"SELECT", 0x528e6, 15344, 42704, dreamsIntro[1].sha},
}
var dreamsIPFTables = []region{
	{"LEVEL1", 0x1e, 58814, 143660, dreamsTables[0].sha},
	{"LEVEL2", 0x38fb6, 66006, 85928, dreamsTables[1].sha},
	{"LEVEL3", 0x6ad22, 56094, 101532, dreamsTables[2].sha},
	{"LEVEL4", 0xa0436, 65894, 85180, dreamsTables[3].sha},
}
