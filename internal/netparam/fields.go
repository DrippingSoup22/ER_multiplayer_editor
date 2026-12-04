package netparam

import "math"

// sparseRefreshShipped is what the game ships in reloadSignIntervalTime1: the
// bits of the integer 5 in an f32 field, about 7e-45. Kept exact so Vanilla
// restores the shipped bytes.
var sparseRefreshShipped = float64(math.Float32frombits(5))

// The editable fields of NetworkParam row 0, grouped by the view that shows
// them. Offsets come from NetworkParam.xml read in order. A hidden field has
// no texts: the editor never shows it, and only Reset to vanilla changes it.
var Fields = []Field{
	{
		Key: "maxBreakInTargetListCount", View: Invader, Label: "Target list size",
		Offset: 0x70, Kind: S32, Min: 1, Max: 20, Default: 5,
		Short: "How many players the game gets from the server to try, one after another, each time you search for a world to invade.\n" +
			"Raise → more tries before the game has to wait and ask again.\n" +
			"Lower → a shorter list; the game waits and asks again more often, even when more targets exist.",
		Long: "When you use an invasion item, such as the Bloody Finger or the Recusant Finger, your game does not connect you to someone else's world at once. It first contacts the matchmaking servers and asks for a list of players it could invade. Those players are online, in an area that allows invasions, and within the character level range the game requires for a match.\n\n" +
			"This setting is how many names are on that list. Your game works through the list one by one, trying to connect to each player. If a connection succeeds, you invade. If it fails, because that player just died, already has an invader, moved to a safe area or has connection problems, the game crosses off that name and tries the next one.\n\n" +
			"If every name fails, the game waits the Search interval and then asks the server for a completely fresh list. A higher number gives you more attempts per round before that wait, which shortens the search in busy sessions.\n\n" +
			"A lower number has the opposite effect: a short list runs out quickly and sends the game back to waiting more often, even when plenty of valid targets exist.",
	},
	{
		Key: "breakInRequestAreaCount", View: Invader, Label: "Area search count",
		Offset: 0x7C, Kind: S32, Min: 1, Max: 20, Default: 5,
		Short: "How many map regions the game searches when it looks for players to invade.\n" +
			"Raise → a wider search, with more candidates in quiet or late-game regions.\n" +
			"Lower → a narrower search; the list can thin out in late-game or off-peak areas.",
		Long: "The world is divided into regions such as Limgrave, Liurnia of the Lakes, Caelid and the Altus Plateau. When the server builds your list of players to invade, it does not necessarily search the whole world at once. This setting is how many regions it looks across.\n\n" +
			"In early, crowded areas like Limgrave it matters little: there are always enough players nearby however few regions are searched. In late-game regions like Farum Azula or the Haligtree the population is much smaller, and a narrow search may return very few players, or none.\n\n" +
			"A higher value casts a wider net, which keeps the list filled during off-peak hours and in quiet late-game areas.",
	},
	{
		Key: "breakInRequestIntervalTimeSec", View: Invader, Label: "Search interval",
		Offset: 0x74, Kind: F32, Min: 4, Max: 30, Default: 30,
		Short: "How long the game waits before asking the server for a new list of players to invade.\n" +
			"Raise → longer gaps between searches; players who just became available can be missed.\n" +
			"Lower → searches come more often, so newly available players show up sooner.",
		Long: "Your game does not search for invasion targets in a continuous stream. It works in cycles: it asks the server for a list of candidates, tries each one, then waits before asking again. This setting is the length of that wait.\n\n" +
			"At the default of 30 seconds, up to half a minute can pass between rounds. During that gap, a player who has just become invadable will not appear until the next round starts. This is why invasions often feel slow even when plenty of targets are online.\n\n" +
			"At 6 to 10 seconds your game checks in much more often. A player who became invadable 5 seconds ago will probably show up in your very next request instead of after the rest of a 30-second wait.\n\n" +
			"Below about 4 seconds there is little to gain: the server needs time to answer each request, so asking faster than that does not improve the results. 6 to 10 seconds is the practical sweet spot.",
	},
	{
		Key: "breakInRequestTimeOutSec", View: Invader, Label: "Request timeout",
		Offset: 0x78, Kind: F32, Min: 4, Max: 20, Default: 20,
		Warning: "Below 7 to 8 s the game starts dropping valid connections to players in other regions, which can take 8 to 20 s to connect. Same-region connections usually take 2 to 5 s, so a very low value gains little and costs you the players from farther away.",
		Short: "How long the game waits for one player to connect before it gives up and tries the next.\n" +
			"Raise → slow or distant connections get time to finish; keep it at 7 to 8 s or more.\n" +
			"Lower → stalled attempts are dropped sooner, but under 7 s you lose connections that would have worked.",
		Long: "Once the game picks a player from its list, it starts a connection with that player's game. Both sides have to acknowledge each other, agree on the session and set up a direct link. This usually takes a few seconds.\n\n" +
			"Sometimes the process stalls. The player may have lost their connection, their game may have crashed, they may have moved to an area where invasions are off, or their network may be blocking you. Then the attempt just hangs.\n\n" +
			"This setting is how long the game waits in that state before it decides the connection will not work and moves to the next name on the list.\n\n" +
			"A higher value gives slow or distant connections more time, which helps if you often invade players far from you. A lower value stops waiting on failing connections sooner and reaches the next player faster, but a connection that was only a little slow may be cut before it finishes.",
	},
	{
		Key: "reloadSignIntervalTime2", View: FindSigns, Label: "Sign refresh interval",
		Offset: 0x1C, Kind: F32, Min: 10, Max: 60, Default: 60,
		Short: "How often the game replaces the summon signs it shows with a fresh list from the server.\n" +
			"Raise → the signs you see grow stale: new ones appear late and gone ones linger.\n" +
			"Lower → the signs stay current; new placements and removals show up sooner.",
		Long: "Summon signs, the golden and red marks on the ground, are not streamed to your game live. Your game downloads a snapshot of the available signs from the server from time to time, keeps it, and shows those signs. Between downloads you see whatever was in the last snapshot, even if things have changed.\n\n" +
			"This setting is how often that snapshot is completely replaced while you play. At the default of 60 seconds, a sign placed just after your last download will not show for you for nearly a minute. A sign from a player who has already been summoned or has left may stay on your screen until the next refresh clears it.\n\n" +
			"A lower value refreshes more often and keeps what you see close to the server's current state. At 10 to 15 seconds, new signs show up soon after they are placed and used ones disappear promptly, so co-op feels much more alive.\n\n" +
			"Going above 60 seconds works in quiet areas with few signs, but feels stale and confusing in busy co-op zones.",
	},
	{
		Key: "reloadSignTotalCount", View: FindSigns, Label: "Sign pool (total)",
		Offset: 0x20, Kind: S32, Min: 5, Max: 20, Default: 20,
		Warning: "This must be at least Sign pool (per cell) and at most Sign buffer cap, or the editor will not save it.",
		Short: "The most signs your game keeps and shows at once after each refresh.\n" +
			"Raise → not possible: the game's own value, 20, is the most this setting allows.\n" +
			"Lower → fewer signs on the ground, however many the server has.",
		Long: "When your game downloads the signs from the server, it does not show every sign the server knows about. It keeps and shows only this many at a time.\n\n" +
			"At the default of 20 you see at most 20 signs on the ground at once. In a popular co-op spot, such as just before a big boss fog gate, the server may have 50, 100 or more active signs. Your game shows only 20 of them and hides the rest.\n\n" +
			"The game ships 20, which is also the most this setting allows, so the editor does not go above it.\n\n" +
			"This value must be at least as large as Sign pool (per cell) and must not exceed Sign buffer cap.",
	},
	{
		Key: "reloadSignCellCount", View: FindSigns, Label: "Sign pool (per cell)",
		Offset: 0x24, Kind: S32, Min: 1, Max: 20, Default: 10,
		Warning: "This must not exceed Sign pool (total), or the editor will not save it.",
		Short: "The most signs the game takes from any one area of the map.\n" +
			"Raise → a crowded area can supply more of the signs you see, with less variety.\n" +
			"Lower → each area adds fewer, so the signs come from more places.",
		Long: "For matchmaking, the game world is divided into an invisible grid of zones. When your game collects signs to fill its pool, it gathers them from all the zones around you. Without a limit, one very popular zone, such as the approach to a famous boss, could fill your whole pool and leave nothing from the surrounding areas.\n\n" +
			"This setting caps how many signs any one zone can add. Even if a zone has a hundred signs, your game takes only this many before moving on to the next zone.\n\n" +
			"The effect is variety: your signs come from several areas instead of one hotspot. It matters most where zones of different crowding sit close together.\n\n" +
			"This value must never be higher than Sign pool (total), which is the ceiling on how many signs you hold at all.",
	},
	{
		Key: "singGetMax", View: FindSigns, Label: "Sign buffer cap",
		Offset: 0x60, Kind: S32, Min: 10, Max: 64, Default: 32,
		Warning: "This must be at least Sign pool (total), or the editor will not save it. The game's servers may also have a limit of their own, so a high value may change nothing.",
		Short: "The most signs the server sends your game in one answer.\n" +
			"Raise → the server may send bigger batches.\n" +
			"Lower → shorter answers; Sign pool (total) cannot fill past this value.",
		Long: "When your game asks the server for signs, the server decides how many to put in its answer. This setting is the most you are willing to receive. However large your sign pool is, you cannot get more signs than this in one refresh.\n\n" +
			"So the two depend on each other: Sign pool (total) is how many signs your game keeps, and Sign buffer cap is the most that can arrive in one answer to fill it. The game ships this at 32, above the pool of 20, so it does not limit the pool at vanilla.\n\n" +
			"The game's own servers may also have a limit that no setting here can change. If you set a high value and see no more signs, you have probably reached that limit.",
	},
	{
		Key: "signDownloadSpan", View: FindSigns, Label: "Sign download span",
		Offset: 0x64, Kind: F32, Min: 10, Max: 30, Default: 30,
		Short: "How often the game fetches small updates, new and removed signs, between full refreshes.\n" +
			"Raise → changes pile up until the next full refresh, and the signs feel static.\n" +
			"Lower → changes arrive sooner and the signs update smoothly.",
		Long: "The game keeps your sign list up to date in two ways. The first is the full refresh set by Sign refresh interval: every so often your game replaces its whole sign list with a fresh download.\n\n" +
			"The second, the one this setting controls, is a lighter update between those full refreshes. Instead of waiting for the next complete reset, your game fetches only the changes: signs that appeared and signs that were removed.\n\n" +
			"Think of the full refresh as a new edition of a newspaper, and this as the corrections that arrive between editions.\n\n" +
			"A lower value brings those corrections more often, so the signs feel continuously alive. A higher value makes the list sit unchanged for longer and then jump all at once at the next full refresh.",
	},
	{
		Key: "summonTimeoutTime", View: FindSigns, Label: "Summon timeout",
		Offset: 0x8, Kind: F32, Min: 10, Max: 120, Default: 45,
		Hidden: true,
	},
	{
		Key: "reloadSignIntervalTime1", View: FindSigns, Label: "Sparse refresh interval",
		Offset: 0x18, Kind: F32, Min: sparseRefreshShipped, Max: 120, Default: sparseRefreshShipped,
		Hidden: true,
	},
	{
		Key: "updateSignIntervalTime", View: PlaceSign, Label: "Sign upload interval",
		Offset: 0x28, Kind: F32, Min: 10, Max: 30, Default: 30,
		Short: "How often your game tells the server your own placed sign is still there.\n" +
			"Raise → fewer reminders; your sign can expire unnoticed during a long wait.\n" +
			"Lower → more reminders; much less chance that your sign vanishes from other players' lists.",
		Long: "When you place a summon sign, you tell the server you want to be summoned from that spot. Signs on the server expire after a while without news: if the server does not hear that you are still there and still waiting, it removes your sign from the lists it gives other players.\n\n" +
			"This setting is how often your game sends that reminder automatically. Think of it as a heartbeat for your sign.\n\n" +
			"At the default of 30 seconds your game confirms twice a minute, which is enough for a short wait. But if you sit by a fog gate for ten or fifteen minutes, there is a real chance that a network hiccup stops one of those reminders, and your sign silently disappears from everyone's view without telling you.\n\n" +
			"At 10 to 15 seconds your game confirms more often, so a single lost message is much less likely to expire your sign. Going above 30 seconds saves a little traffic but makes a silent loss during a long wait more likely.",
	},
	{
		Key: "signUpdateSpan", View: PlaceSign, Label: "Sign upload span",
		Offset: 0x68, Kind: F32, Min: 10, Max: 60, Default: 60,
		Short: "How often your game sends the server what is going on with the signs around you.\n" +
			"Raise → the server's picture of your area grows stale, and other players notice.\n" +
			"Lower → more frequent updates; nearby players see signs more accurately.",
		Long: "Signs are kept in sync in two directions. Sign refresh interval and Sign download span cover how your game downloads signs from the server. This setting covers the other direction: how often your game uploads what is happening with signs around you.\n\n" +
			"The server needs this to stay accurate. If signs are placed, removed or used in your area, it has to know, so that it gives correct information to other players searching nearby.\n\n" +
			"The effect is mostly indirect: it does not change what you see, but it changes what other players see when they look for signs in your area. A lower value keeps the server's picture of your surroundings current, which improves the sign experience for the players nearby.\n\n" +
			"A much higher value can leave a visible delay between what happens near you and when other players see it.",
	},
	{
		Key: "reloadVisitListCoolTime", View: Hunter, Label: "Visit list cooldown",
		Offset: 0x180, Kind: F32, Min: 5, Max: 20, Default: 20,
		Short: "How long the game waits between checks for an invaded world that needs a Hunter (Blue Cipher Ring).\n" +
			"Raise → less frequent checks; you react to new invasions more slowly.\n" +
			"Lower → more frequent checks; you are sent closer to the moment an invasion starts.",
		Long: "When you wear the Blue Cipher Ring, your game keeps checking a server for invaded worlds that need a Hunter. It does not watch continuously: it checks, waits a set time, then checks again.\n\n" +
			"This setting is how long that wait is.\n\n" +
			"At the default of 20 seconds your game asks about three times a minute. If an invasion starts between two checks, your game does not see it until the next one. When invasions start and end quickly, missing that window can mean you are never sent to that invasion at all.\n\n" +
			"At 5 to 8 seconds your game checks much more often, which greatly narrows the gap between an invasion becoming available and you being sent to it. Below about 3 seconds there is little more to gain, because the server needs time for each request however often you ask.\n\n" +
			"Raising it above the default only makes you respond more slowly, with nothing in return.",
	},
	{
		Key: "maxVisitListCount", View: Hunter, Label: "Visit list size",
		Offset: 0x18C, Kind: S32, Min: 1, Max: 20, Default: 5,
		Short: "How many invaded worlds the game gets per search to try, one after another, as a Hunter. It works like Target list size does for invaders.\n" +
			"Raise → more worlds to try per search; fewer wasted waits.\n" +
			"Lower → a smaller list; more searches end without sending you anywhere.",
		Long: "Each time the Blue Cipher Ring search runs, your game gets a list of invaded worlds you could enter as a Hunter. It tries them one by one, checking that your level fits, that there is room for another phantom and that a connection can be made.\n\n" +
			"This setting is how long that list is. At the default of 5 you get five options per search. If all five fail, because the invader was already defeated, the host moved to a safe area, the level ranges do not match or the connection fails, the search ends without sending you anywhere and the wait begins again.\n\n" +
			"A longer list gives more options before a search is wasted. In busy PvP periods the server may have many invaded worlds to offer, but many may not suit your level or weapon upgrades. A longer list gives you more chances of a match in each search instead of another full wait.\n\n" +
			"It works exactly like Target list size in the invasion system: both set how many candidates the game tries per round.",
	},
	{
		Key: "maxCoopBlueSummonCount", View: Hunter, Label: "Co-op blue summon cap",
		Offset: 0x184, Kind: S32, Min: 1, Max: 2, Default: 2,
		Short: "The most Blue Phantoms your own game allows in a world at once.\n" +
			"Raise → not possible: 2 is the game's own value and the most this setting allows.\n" +
			"Lower → fewer Blue Phantoms than the game intends.",
		Long: "In an online session there is a limit to how many Blue Phantoms, the Hunters brought in by the Blue Cipher Ring, can be in one world at the same time. The limit is checked in two places: by your own game, and by the game's servers.\n\n" +
			"This setting is only your own game's check. The servers enforce their own limit separately, and in standard online play that is the one that decides. So this value cannot give you more Blue Phantoms than the servers allow.\n\n" +
			"The game ships 2, which is also the most the editor allows. Lowering it to 1 only holds your game below what the servers intend, and makes co-op less effective for nothing in return.",
	},
	{
		Key: "reloadSearchCoopBlueMin", View: Hunter, Label: "Co-op search min",
		Offset: 0x190, Kind: F32, Min: 5, Max: 30, Default: 30,
		Warning: "This must not exceed Co-op search max, or the editor will not save it.",
		Short: "The shortest wait before the next Hunter search. Each wait is picked at random between this and Co-op search max.\n" +
			"Raise → even the shortest wait gets longer.\n" +
			"Lower → a lower floor; the gain is small unless the maximum comes down too.",
		Long: "Between Hunter searches, your game waits a random time before it checks for invaded worlds again. The wait is not fixed: it is picked somewhere between a minimum and a maximum. This setting is the minimum.\n\n" +
			"The randomness has a reason: if every player with the Blue Cipher Ring checked the server at the same instant, the spike in traffic could cause problems for everyone. The random spread has different players check at slightly different times.\n\n" +
			"The minimum is the shortest wait that can ever happen. But because the wait is picked at random between the two values, the average is halfway between them. At the defaults, 30 seconds minimum and 180 seconds maximum, the average wait is 105 seconds.\n\n" +
			"Lowering only the minimum from 30 to 5 seconds brings the average to about 92 seconds. That helps, but only a little. The maximum has a far bigger effect on the average, so lowering both together gives the most noticeable improvement in how soon you are sent.",
	},
	{
		Key: "reloadSearchCoopBlueMax", View: Hunter, Label: "Co-op search max",
		Offset: 0x194, Kind: F32, Min: 20, Max: 180, Default: 180,
		Warning: "This must not be below Co-op search min, or the editor will not save it.",
		Short: "The longest wait before the next Hunter search. The average wait is halfway between the minimum and this.\n" +
			"Raise → longer worst-case waits.\n" +
			"Lower → the best single way to be sent sooner; no more very long waits.",
		Long: "This is the partner of Co-op search min: it sets the upper end of the random wait between Hunter searches. Before each new search, the game picks a random time between the minimum and this maximum.\n\n" +
			"Because the wait is spread evenly between the two values, the average is exactly halfway: (minimum + maximum) ÷ 2. The maximum therefore has the biggest influence on how soon you are sent.\n\n" +
			"At the defaults, 30 seconds minimum and 180 seconds maximum, the average wait is 105 seconds, and the worst case is 180: you could wear the ring for three minutes without being sent, on bad luck alone. Lowering the maximum to 45 seconds with the minimum at 30 brings the average down to about 37 seconds.\n\n" +
			"For the fastest results, lower both to a narrow range. A minimum of 5 seconds and a maximum of 20 give an average of 12 seconds, about 8 times faster than the default, and still keep the random spread that stops every Hunter from asking at the same moment.\n\n" +
			"This must always be at or above the minimum.",
	},
	{
		Key: "allAreaSearchRateCoopBlue", View: Hunter, Label: "Co-op all-area rate (%)",
		Offset: 0x1D8, Kind: U8, Min: 0, Max: 100, Default: 30,
		Short: "The chance, in percent, that a Hunter search covers the whole map instead of only your area.\n" +
			"Raise → more searches go map-wide, so you are sent more often when your area is quiet.\n" +
			"Lower → searches stay local, with better connections but fewer invasions found.",
		Long: "When the game looks for an invaded world to send you to, it can search close to where you are on the map, or the whole world. Local searches tend to connect you with players who have better network proximity, since players in the same region usually share internet infrastructure. But if no invasions are happening nearby, a local search keeps coming up empty.\n\n" +
			"This setting is how often a search covers the whole map instead of staying local. On each search the game rolls a random number: if it falls below this percentage, the search goes map-wide; otherwise it stays local.\n\n" +
			"At the default of 30%, about one search in three covers the whole world. Raising it should help when few invasions happen near you, but its effect has never been measured, so the presets keep 30% and any higher value is your choice, up to 100%.\n\n" +
			"The trade-off: a map-wide match may connect you with a player in a distant country, with noticeably higher latency. Whether that is worth it depends on whether you care more about being sent often or about the quality of the connection.",
	},
	{
		Key: "allAreaSearchRateVsBlue", View: Hunter, Label: "Hunter all-area rate (%)",
		Offset: 0x1D9, Kind: U8, Min: 0, Max: 100, Default: 30,
		Short: "The same chance, in percent, for a second kind of call that sends a Hunter in.\n" +
			"Raise → more searches of this kind go map-wide.\n" +
			"Lower → these searches stay local.",
		Long: "The Blue Cipher Ring can be set off in more than one way. The main one, set by Co-op all-area rate, applies when a player using the White Cipher Ring calls for help. This setting is the same chance for a second kind of call.\n\n" +
			"The game does not tell players when each kind applies. Keeping this value close to Co-op all-area rate is a safe choice. Setting them apart is possible if you want to tune the two kinds separately.",
	},
	{
		Key: "allAreaSearchRateBellGuard", View: Hunter, Label: "Bell-guard all-area rate",
		Offset: 0x1DA, Kind: U8, Min: 0, Max: 100, Default: 30,
		Hidden: true,
	},
}
