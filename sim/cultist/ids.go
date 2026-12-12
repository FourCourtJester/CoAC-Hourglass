package cultist

// The Cultist's spells by their first rank, as the server's scripts name them, and its talents by
// the spell of their first rank.
const (
	// The class's spells.
	bladeOfTheEmpire = 500720
	hammerOfTwilight = 805116
	entropicSlam     = 804152
	gazeOfCthun      = 500110
	horrorbolt       = 800416
	wrath            = 800413 // Wrath of the Black Empire
	eldritchShock    = 808036
	sanityTap        = 802575
	restoreSanity    = 801157
	tentacleOfCthun  = 801153
	presenceCthun    = 803339
	presenceYogg     = 803082
	presenceYshaarj  = 803035
	presenceNzoth    = 803037
	voidShield       = 500715
	satiate          = 804275

	// The class tree.
	rapidIncantations = 301181
	blackPrayer       = 805110
	visionOfDoom      = 520388
	eldritchCommand   = 302015

	// Corruption.
	darkwither           = 800446
	eldritchDevastation  = 802727
	obliterationBeam     = 805572
	psychicSuppression   = 800432
	ancientCurse         = 500712
	hourOfTwilight       = 255275
	corruptingWhispers   = 92130
	servantOfCthun       = 300296
	darkMagician         = 563123
	mindRotTalent        = 300300
	eldritchScreams      = 525049
	corruptMind          = 560109
	unrelentingVoid      = 704527
	wrathRevelation      = 706245 // Dark Revelation on Horrorbolt and Wrath of the Black Empire.
	darkRevelation       = 300313 // Dark Revelation on all damage (level 40).
	whispersOfCthun      = 807512
	corruptorsGaze       = 802048
	worrysomeIdol        = 706917
	horrificVisions      = 707753
	glimpseOfMadness1    = 500719
	glimpseOfMadness2    = 500767
	yawningDecay         = 706909
	embraceTheVoidTalent = 300307
	misery               = 300298
	depthsOfMadness      = 706911
	abyssalDestruction   = 300308
	apocalypticSkies     = 301200
	blessingOfCthun      = 301255
	twilightHorror       = 560977
	sundererOfRealities  = 301068

	// Godblade.
	rift                = 806250
	handOfNzoth         = 704869
	voidforgedEdge1     = 704871
	voidforgedEdge2     = 707749
	voidforgedEdge3     = 707785
	shadowOfTheVoid     = 574318
	shadowStrikes       = 707640
	netherstrike        = 806222
	hystericalMomentum  = 300275
	voidseeker          = 560320
	touchOfTheVoid      = 680508
	encroachingPresence = 300280
	twilightsCall       = 301180
	godBlade            = 680377
	tentacleOfNzoth     = 572103
	endTimes            = 805115
	voidStrength        = 805121
	eyeOfNzoth          = 802728
	whoNeedsSanity      = 681106
	instillingFear      = 527268
	eldritchObelisk     = 560321
	nutcase             = 805117
	voidborne           = 681104
	twilightDomination  = 520405

	// Dreadnought.
	twilightShieldtoss = 524876
	dreadnoughtPassive = 680750 // Reaching 100 Insanity brings no Total Madness.
	dreadnoughtForm    = 567524
	dreadfall          = 806175
	tentacleOfYshaarj  = 802044
	bouncingThoughts   = 680607
	malignantArmor     = 680569
	deepSecrets        = 582307
	twilightIncarnate  = 681087
	waveringHope       = 560502
	eldritchBastion1   = 560091
	eldritchBastion2   = 561336
	blackEmpireForm    = 680557
	eldritchEntities   = 681425
	voidStrikes        = 680609
	dreadful           = 680579
	voidAugmentation   = 680575
	blessingOfYshaarj  = 801968
	eldritchForce      = 681474

	// Heretic.
	malevolence         = 500714
	hereticPassive      = 92131 // Reaching 100 Insanity brings no Total Madness.
	heraldOfDepths      = 520326
	eldritchEye         = 802049
	handOfYoggSaron     = 704476
	prophecyForetold    = 504642
	forbiddenStrength   = 301258
	saroniteBlessing    = 301262
	powerOfYoggSaron    = 806264
	blessingOfYogg      = 807128
	horrificRevelations = 524877
)

// The spells theirs cast, put up or hit with.
const (
	gazeDamage          = 520332
	beamDamage          = 805573
	shockDamage         = 808045 // Eldritch Shock's hit, of the level 60 rank.
	curseDelayed        = 354191
	yawningDecayStacks  = 712291
	yawningDecayDot     = 706910
	sundererStacks      = 301067
	abyssalStacks       = 300605
	madnessDebuff       = 804369
	unrelentingDebuff   = 706908
	mindRot             = 560943
	whispersProc        = 805606 // The aura Corrupting Whispers procs from.
	whispersBuff        = 706725
	presenceCthunHaste  = 803340
	presenceYoggDamage  = 803083
	despoiledGround     = 805180
	despoiledCurse      = 807632 // Presence of Y'Shaarj's curse, whose numbers Despoiled Ground has.
	blackPrayerDot      = 806039
	visionOfDoomHit     = 520450
	suppressionDebuff   = 803746
	highInsanityHelper  = 573315 // Over 60 Insanity: Obliteration Beam +20%.
	instillingFearBuff  = 573272
	worrysomeIdolMana   = 504829
	apocalypticSkiesHit = 301988
	miseryCooldowns     = 300297
	wrackedMind         = 805801
	tentacleDamage      = 804999
	commandDamage       = 573311
	thoughtseize        = 806596
	obeliskBuff         = 560322
	shadowBuff          = 300277
	momentumBuff        = 300274
	voidforgedHit       = 707750
	riftHit             = 807083
	touchDebuff         = 572046
	encroachingCooldown = 505168
	voidseekerBuff      = 561288
	dominationCooldown  = 520872
	insanityAura        = 500706
	satiateTick         = 804277
	satiateInsanity     = 804209
	dreadfallHit        = 807815
	tentacleSlam        = 802046
	waveringHopeBuff    = 630891
	blackEmpireBuff     = 680556
	dreadfulCooldown    = 681475
	manifestation       = 680573
	eldritchForceHit    = 680576
	eldritchForceStacks = 681532
	eldritchForceReady  = 681794
	saroniteBuff        = 600327
	prophecyMana        = 505172
	yoggMonstrosity     = 806769
)
