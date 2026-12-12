package ranger

// The Ranger's spells by their first rank, as the server's scripts name them, and its talents by the
// spell of their first rank.
const (
	// The class's spells.
	quickShot       = 500074
	wildStrike      = 800083
	wildStrikeOff   = 560962
	skullpiercer    = 802036
	flank           = 804940
	toxicDart       = 807237
	serratedShot    = 500073
	uncoverWeakness = 572178
	instinct        = 801434
	rustyShiv       = 561315
	rustyShivHit    = 681459
	elude           = 801345
	advantageStacks = 804329
	feralPressure   = 534605

	windrunnersReach1 = 573043
	windrunnersReach2 = 573069
	dreamFlowers      = 92117
	forestHerald      = 800150
	highlander        = 707534
	highlanderStacks  = 707539
	highlanderReady   = 712427
	throwWeapon       = 2764
	shootWeapon       = 3018

	// The quivers and what they add.
	skirmishersQuiver = 801069
	poisonQuiver      = 800260
	poisonArrow       = 500104
	searingQuiver     = 500103
	fireArrows        = 681109
	lightQuiver       = 800261
	huntingQuiver     = 800262

	// Horns.
	hornOfPerseverance = 800088
	hornOfEndurance    = 806359

	// What it puts on its allies, and keeps up.
	footpads         = 523489
	woodsmans        = 800266
	greaterFootpads  = 523513
	greaterWoodsmans = 680294
	wildBlessing     = 681527

	// The class tree.
	elusiveCharacter  = 560340
	elusiveBuff       = 705046
	snapseed          = 804027
	cutthroat         = 800359
	pinpointAccuracy  = 801468
	pinpointFocus     = 801471
	woodlandAdept     = 570015
	sly               = 560339
	enduranceTraining = 705039
	guise             = 520753
	lethalCunning     = 704320
	lethalCunningBuff = 704321
	woodlandStalker   = 705034
	guileOfTheRanger  = 520353
	guileBuff         = 520545
	elvenTactics      = 560701
	rapidStrikes      = 560341
	rapidStrike       = 560342
	onslaught         = 801951

	// Archery's spells and what they cast.
	precisionShot    = 500075
	skirmish         = 802039
	huntingShot      = 801191
	hawkeyeArrow     = 801192
	deadshot         = 520227
	neurotoxin       = 500071
	incendiaryShot   = 524870
	incendiaryArrows = 524869
	incendiaryBlast  = 570182
	brutalShot       = 570014
	corrosiveShot    = 572419
	piercedBleed     = 782754

	// Archery's talents and what they put up.
	skirmisher         = 92115
	skirmishersDart    = 500022
	studdedArrows1     = 300706
	studdedArrows2     = 301359
	opportunist        = 807493
	snipersFocus       = 680470
	snipersRefund      = 807318
	aQuickDemise       = 560810
	maximumPower       = 560688
	huntingPrecision   = 524867
	serrations1        = 705050
	serrations2        = 707850
	swiftshot          = 705028
	swiftshotDebuff    = 800578
	corrosiveTalent    = 572372
	superbShot         = 301249
	superbFocus        = 561183
	bleedingEdge       = 300460
	hawkeye            = 800358
	whereItHurts       = 804178
	whereItHurtsDebuff = 567588
	archeryMaster      = 706281
	lightArrows        = 681292
	masterfulArchery   = 680469
	masterfulBuff      = 680471
	pierced            = 705033
	headshotsOnly      = 680931
	headshotsBuff      = 573202
	sharpshooter       = 582855
	elvenEnchantments  = 705054
	elvenBuff          = 560698
	silentButDeadly    = 524873
	silentBuff         = 524872

	// Brigand's spells and what they cast.
	ravage         = 803851
	assault        = 803108
	suckerPunch    = 681235
	suckerPunched  = 681498
	fightingDirty  = 684329
	playingDirty   = 681787
	hookReady      = 803857
	dirtyBlades    = 680276
	dirtyBladesHit = 520571
	hookshot       = 800360
	hooked         = 803852
	quills         = 560966
	outmaneuver    = 557325
	decoyStrike    = 557328
	skewer         = 800093
	vipersBite     = 803104
	vipersStrike   = 803105
	vipersVenom    = 803106
	barbedBleed    = 801472

	// Brigand's talents and what they put up.
	ravager          = 92116
	banditry1        = 520574
	banditry2        = 520879
	knuckleduster    = 806957
	knucklesFocus    = 525081
	beatdownTalent   = 705047
	beatdownReady    = 801437
	bountyHunter     = 803114
	bountyDebuff     = 560722
	highwayman       = 707744
	highwaymanBuff   = 704545
	ambuscade        = 705053
	ambuscadePolearm = 707887
	rubItIn          = 705085
	lodgeTraining1   = 803113
	lodgeTraining2   = 803855
	wildMan          = 560344
	underhanded1     = 705061
	underhanded2     = 707884
	lacerations      = 573044
	markedForDeath   = 806973
	markedBuff       = 806974
	tipOfTheSpear    = 807023
	dirtyFighter     = 806978
	stonemasons      = 524654
	dastardly        = 706483
	instinctual      = 707319
	instinctualBuff  = 520572
	barbedQuills     = 800077

	// Farstrider's spells and what they cast.
	woodlandArrow   = 806368
	emeraldArrow    = 804712
	enchantedFlare  = 801935
	queldoreiPoison = 586212
	falconsCall     = 804715
	whipvine        = 806342
	thalassianBrand = 560805
	pecking         = 570749

	// Farstrider's talents and what they put up.
	falconstrikeTalent  = 573060
	falconstrikeReady   = 573338
	falconstrikeCounter = 573248
	cunning1            = 520615
	cunning2            = 520878
	falconCharmer       = 705076
	queldoreiTalent     = 560802
	forestFighter       = 706282
	dragonhawkTamer     = 573056
	guidance            = 532261
	falconsAid          = 705075
	phoenixPlumes       = 705074
	threadTheNeedle     = 524831
	threadedBuff        = 503647
	huntingTactics      = 300897
	peckingTalent       = 570737
	plumesOfWar         = 705071
	plumesBuff          = 705078
	coordinationTalent  = 520621
	coordinationBuff    = 520622
)
