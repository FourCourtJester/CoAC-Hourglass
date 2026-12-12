package suncleric

// The spells every Sun Cleric has, by first rank.
const (
	sunflare      = 800231
	horusath      = 500154
	gavelOfLight  = 800611
	gavelOfGrace  = 800614
	gavelOfWrath  = 800617
	dawnCast      = 804584
	dawnBuff      = 807440
	paragon       = 680639
	dawnfall      = 806118
	radiance      = 800054
	radianceHit   = 800038
	glare         = 805583
	newDay        = 800600
	conquest      = 800764
	ascension     = 500152
	revelation    = 503651
	resplendence  = 806159
	solarFlare    = 807175
	energizeShare = 504722
	judgementDay  = 806121
	chosen        = 800622
	illumination  = 500143
	shine         = 800357
	cascade       = 500141
	sanctify      = 524968
	injunction    = 800624
	chains        = 801524
	rayOfIllum    = 801428
	solarPrayer   = 806479
	sunStride     = 680700
	circle        = 520647
	blessingAnshe = 804058
	revivify      = 801790
	rejuvenating  = 807240
	solInvictus   = 807732

	devotionDawn     = 572384
	greaterDawn      = 572390
	devotionEmperors = 572552
	greaterEmperors  = 572553
	devotionGrace    = 800852
	greaterGrace     = 681160
	devotionRadiance = 575040
	greaterRadiance  = 575045

	// The Vows, and what they deal.
	vowOfRadiance = 803489
	radianceCopy  = 803490
	vowOfDawn     = 803491
	dawnBounce    = 803493
	bounces       = 803492
	vowOfGrace    = 803719
	graceShare    = 504775
	graceMana     = 504877
	vowOfEclipse  = 807435
	eclipseBurn   = 505340
	eclipseMore   = 807444
	eclipseCopy   = 807215
	vowOfLight    = 807547
	vowOfValkyr   = 807749
	valkyrMain    = 506824
	valkyrOff     = 506823

	blessedArmor  = 300334
	pureLight     = 300314
	pureLightBuff = 301341
	sintorcher    = 704909
	nysoni        = 520639
	hegemony      = 561204
	twilight      = 704579
	devoted       = 681436
	missingMana   = 504679
	finalVows     = 707528
)

// Piety's.
const (
	dawnsear     = 500146
	sunriseOrSet = 92135
	sunrise      = 500477
	sunset       = 500511
	flame        = 806060
	flameHit     = 807058
	rapture      = 806477
	concord      = 301266
	sunDown      = 572752
	sunDownHit   = 572753
	scorched     = 572754
	sunRay       = 504764
	sunRayReady  = 803238
	sunGate      = 802161
	sunwell      = 560123

	searing      = 806021
	scorchMarks  = 807059
	conduit      = 300321
	heavensFire  = 300369
	purgation    = 806024
	struck       = 300723
	purged       = 806025
	sunsHope     = 560276
	hopeMark     = 706733
	cityOfLight  = 301239
	cityShare    = 302896
	radiantFury  = 300325
	absolution   = 804632
	absolved     = 573449
	holyFervor   = 300323
	fathersFlame = 806458
	grace        = 504070
	pious        = 300943
	harshLessons = 804625
	comingDawn   = 560861
	comingCut    = 560860
	herald       = 804630
	heralded     = 804631
	learning     = 300360
	learned      = 301265
	spears       = 804629
	speared      = 807299
	heretics     = 560857
	hereticsBuff = 560856
	triumph      = 300367
	dayCycles    = 300361
	cycleCut     = 301176
	burningHeat  = 704908
	duality      = 806116
	twinFlames   = 807061
	twinCopy     = 807078
	sunPower     = 807077
	piousFlames  = 520644
)

// Valkyrie's.
const (
	execution     = 800626
	executionMain = 800691
	executionOff  = 802566
	executionMana = 807451
	arbiterGrace  = 301313
	arbiterShare  = 807446
	justice       = 520359
	// Justice's strikes are spells of their own for each of its ranks; these are the last ones.
	justiceMain  = 572850
	justiceOff   = 572045
	sunslam      = 805629
	sunslamHit   = 805639
	champion     = 800612
	championCopy = 807853
	valkyrsCall  = 520024
	valkyrsLand  = 570034
	pendant      = 680630
	sunstorm     = 760379
	retribution  = 680624
	retributed   = 570147

	valkyrsGrip1 = 807507
	valkyrsGrip2 = 807873
	odyn         = 806699
	sunsworn     = 802935
	sunswornMana = 504619
	fervor       = 680622
	fervent      = 680623
	atone        = 680619
	giftOfTheSun = 680618
	sunsGift     = 680656
	alwaysSunny  = 707414
	sunnyCut     = 712380
	halberd      = 681252
	halberdCut   = 681263
	purity       = 806058
	trial        = 805581
	trialCut     = 807445
	marchOfThe   = 560534
	blessedMagic = 560111
	vindicator1  = 704938
	vindicator2  = 707773
	empowerment  = 707081
	empowered    = 657125
	holyGiant    = 681337
	lightsBless  = 300318
	blessCut     = 570145
	knight       = 805647
	valkyrsPower = 520646
)

// Seraphim's.
const (
	dawnbreak     = 800654
	hammer        = 804751
	hammerHit     = 804752
	solarNova     = 680621
	novaCut       = 524858
	bulwark       = 560095
	calm          = 804057
	justicar      = 806980
	judged        = 572067
	scroll        = 680646
	eclipseBurst  = 704931
	eclipse       = 704929
	chosenKing    = 707079
	anointed      = 524998
	kings         = 561327
	kingsCut      = 680671
	bastion       = 704928
	bastionBuff   = 704926
	valiance      = 680643
	arrival       = 503690
	arrivalBuff   = 503691
	adjudicator   = 704903
	adjudicated   = 707774
	judgement     = 680645
	clarity       = 704935
	solarDiscern  = 807654
	againstDark   = 707078
	sunTouched    = 561023
	angelPresence = 92137
)

// Blessings'.
const (
	bless        = 804247
	blessingAbs  = 804249
	absolutionOf = 804252
	blessingRet  = 804254
	blessingPur  = 804253
	blessingTri  = 804250
	daybreak     = 500147
	mercy        = 504848
	invigoration = 806123
	holyForm     = 805301
	savior       = 300343
	ancient1     = 300351
	ancient2     = 301345
	ancient3     = 301817
	emptyForm    = 800602
	pureHeart    = 582832
	pureHearted  = 582837
	appraisal    = 300353
	battleCleric = 300347
	battling     = 562316
	holyBlessing = 520645
	hotSpot      = 301256
	fortuitous   = 561328
	sunlight     = 92136
	guidance1    = 681064
	guidance2    = 681470
	solemn       = 804269
	blessMana    = 805360
	astray       = 300357
	luminary     = 547214
)
