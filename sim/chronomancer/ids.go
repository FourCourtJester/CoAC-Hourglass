package chronomancer

// The Chronomancer's spells by their first rank, as the server's scripts name them, and its talents
// by the spell of their first rank.
const (
	// The class's spells.
	unmake        = 804418
	decomposition = 800856
	discordance   = 503875
	gravityBomb   = 801281
	pastMistakes  = 520043
	hasten        = 801304
	timeOut       = 802229

	// What it puts on its allies, and keeps up.
	chromiesWisdom         = 801523
	nozdormusWisdom        = 572391
	greaterChromiesWisdom  = 680307
	greaterNozdormusWisdom = 572396
	accelerate             = 572633
	decelerate             = 572632
	infiniteShield         = 520457

	// What they cast or put up.
	gravityBombHit = 801282
	hastyStrike    = 803706
	hastenStrikes  = 803382 // The share of a hit Hasty Strike deals again.

	// The class tree.
	impeccableTiming   = 560949
	unearthedPools     = 574309
	unmakerOfRealities = 706107
	aheadOfTheGame     = 560948
	aheadPower         = 592010

	// Infinite's spells.
	timerend           = 801291
	meltReality        = 806335
	chromaticShard     = 801292
	incarnationOfChaos = 570067

	// Infinite's tree.
	infinitePower        = 92118
	infinitePowerCut     = 503946
	anomalySpikes1       = 503825
	anomalySpikes2       = 504886
	anomalySpike         = 503826
	mindMeltTalent       = 572771
	mindMelt             = 572851
	shardStacks          = 503829
	chronological        = 592008
	chronologicalBuff    = 542728
	timeMeansNothing     = 572357
	timeMeansNothingHit  = 572405
	hourglassOfEternity  = 806337
	hourglassHaste       = 504726
	excruciatingDiscord  = 582356
	chaosFusion          = 807578
	chaosFusionBuff      = 807755
	pureChaos            = 807569
	timeLoop             = 807571
	paradoxTalent        = 680946
	paradox              = 680947
	giftOfTheTimeways    = 704487
	giftHaste            = 503903
	shiftingChaos        = 706059
	shiftingChaosBlast   = 801269
	magicErosionTalent   = 706046
	magicErosion         = 570060
	aeonRend             = 583248
	nullOrbsTalent       = 572722
	nullOrbs             = 572723
	chaoticTime          = 583245
	chaoticTimeCut       = 583258
	infiniteKeeper       = 806312
	infiniteKeeperVortex = 806313
	meltCopyShare        = 504727
	meltCopy             = 807570
)

// Artificer's, and what the wand does for it.
const (
	wandOfTime        = 520175
	artificersWand    = 561357
	artificersHit     = 561064
	shatterEcho       = 804503
	arcCollision      = 524853
	singularityCore   = 804438
	singularityHit    = 804437
	fluxEmitter       = 804435
	paradoxCannon     = 806203
	aetherCompression = 804436

	echoFragments     = 92120 // Wand of Time and Artificer's Wand generate Echo Fragments.
	echoFragment      = 804455
	arcDuration       = 807711 // What each fragment adds to Arc Collision's duration.
	cavernsOfTime     = 520166
	discovery         = 500116
	discoveryStacks   = 704197
	discoveryHit      = 806201
	archaeology       = 560130
	elderWandTalent   = 560129
	elderWand         = 560128
	convergence       = 807588 // Temporal Convergence
	conductionBurst   = 804452
	crystalCannon     = 806204
	crystalCannonHit  = 560134
	clockedInTalent   = 706076
	clockedIn         = 520168
	reverseEngineer   = 520875
	reverseHaste      = 520936
	replenishment     = 1257670
	timeIsACircle     = 806206
	circleExtension   = 524962
	magicSensitivity1 = 520171
	magicSensitivity  = 520177
	splittingTime     = 706130
	splittingStrike   = 555731 // the burst Splitting Time sets off, since live-2026-12-20
	splittingPassive  = 555733 // its Auto Shot passive, for the chance
	resonance         = 706079
	resonanceCut      = 570084
	pulseDriver       = 706121
	intuition         = 807589
	cheatingTime      = 524945
	cheatingExtension = 524944
	threadsOfEternity = 806209
	threadOfEternity  = 572127
	wandMastery       = 806216

	// Spells the server has and the sim's data doesn't: what a consumed Thread of Eternity does.
	threadExplosion = 572168
	threadShatter   = 572166
)

// Time's, for the damage it deals.
const (
	epoch           = 801270
	ripple          = 806296
	aeonOfOblivion  = 806293
	aeonOfRenewal   = 806290
	aeonResilience  = 806291
	aeonProtection  = 806292
	oblivionCopy    = 583921
	ripplingPulse   = 560387
	ripplingChannel = 560388

	eternityWarper    = 806301
	sandsOfLife1      = 560383
	sandsOfLife2      = 560283
	sandsOfTime       = 804488
	carbonDating      = 706102
	endlessSands      = 806338
	endlessSandsBuff  = 806728
	timeless          = 706131
	wondersOfTime     = 560541
	shimmeringShard   = 806302
	shimmer           = 806303
	throughTheAeons   = 560310
	throughTheAeonsUp = 560311
	aRippleInTime     = 706096
	aRippleInTimeCut  = 706783
	idealTime         = 807036
	idealTimeBuff     = 807210
	nozdormusGaze     = 807691
	nozdormusMana     = 504838
)
