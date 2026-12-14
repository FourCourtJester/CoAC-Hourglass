package stormbringer

// The spells and talents that Lightning and Wind play, by the spell of their first rank where they have ranks.
const (
	staticCharge = 803102 // Static, whose stacks raise some talents' chances.

	// The class's spells, and what they cast.
	callLightning   = 500040
	shock           = 804020
	shockTicks      = 560336 // Shock's damage over time.
	shockShare      = 707058 // The share of the hit each of its ticks deals.
	discharge       = 805288
	electrocute     = 801844
	conjureStorm    = 800227
	bodyOfLightning = 500041
	bodyHit         = 800406
	eyeOfTheStorm   = 806307
	eyeTick         = 806308
	eyeBlast        = 806455
	atmospheric     = 803565
	barometric      = 803563
	crushing        = 803564
	stabilizing     = 572399

	// The class tree.
	ascendance         = 681110
	thunderKing        = 804591
	thunderFist        = 800020
	ragingStorm        = 800014
	conjurationMastery = 300595
	eyeOfTheTornado    = 706297
	stormChaser        = 300612
	stormChasing       = 300915
	waterfall          = 806412
	waterfalls         = 807661

	// Lightning's spells, and what they cast.
	armOfThorim      = 801847
	forkedLightning  = 801851
	volt             = 500928
	lightningCage    = 560030
	rideTheLightning = 800099

	// Lightning's talents, and what they put up or cast.
	electrocutioner = 92096
	electrocuting   = 804592
	thunderous      = 804827
	superconductor  = 705646
	thorimsGift     = 570173
	thorimsPatch    = 570174
	strikesTwice    = 804828
	lightningRod    = 300609
	criticalCircuit = 807314
	thundershocker  = 300610
	stormRooted     = 807712
	sparks          = 301298
	sparked         = 706729
	titanstorm      = 801869
	titanstormCut   = 801854
	darkSkies       = 300593
	darkened        = 680855
	fluxArc         = 705643
	fluxMark        = 804832
	fluxHit         = 705644
	electricCharge  = 704149
	electricCharges = 800299
	chargedConduit  = 803790
	lordOfLightning = 707618
	lordly          = 801841
	thunderWave     = 705692
	thunderWaveHit  = 707220

	// Wind's spells, and what they cast.
	aeroblast       = 501455 // Its rank at level 60, as Updraft's: they take the places of other spells, so neither has a first one.
	aeroblastEcho   = 802750
	tempestCalling  = 707615
	updraft         = 570166
	firstUpdraft    = 802354 // The one the Air Elemental casts.
	gale            = 804036
	kissOfTheClouds = 500039
	unshackle       = 706625
	skyfall         = 804830
	skyfallHit      = 807133
	skyfallReady    = 807134
	nimbus          = 704212
	windpelt        = 806016
	airElemental    = 92097
	exhale          = 705672
	pullingWindsurf = 500042

	// Wind's talents, and what they put up or cast.
	stormBond        = 500580
	invigoration     = 705700
	invigorated      = 680918
	evergale         = 705717
	masterAirbender  = 705719
	giftOfAir        = 705715
	gifted           = 804033
	cyclonesRecharge = 300827
	cyclonesCut      = 300828
	aeromancy        = 705708
	wrathOfAlAkir    = 300834
	unshackledLonger = 300835
	hurricanes       = 300839
	unshackledSelf   = 570129
	comfortingWinds  = 704209
	comforted        = 584235
	auratScripts     = 712431
	auratChance      = 712488
	auratGale        = 500019
)
