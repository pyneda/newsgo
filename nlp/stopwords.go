package nlp

var Languages = map[string]string{
	"en": "English", "es": "Spanish", "fr": "French", "de": "German",
	"it": "Italian", "pt": "Portuguese", "ru": "Russian", "zh": "Chinese",
	"ja": "Japanese", "ar": "Arabic", "ko": "Korean", "hi": "Hindi",
	"nl": "Dutch", "sv": "Swedish", "fi": "Finnish", "tr": "Turkish",
	"pl": "Polish", "da": "Danish", "cs": "Czech", "no": "Norwegian",
	"uk": "Ukrainian", "hu": "Hungarian", "el": "Greek", "vi": "Vietnamese",
	"th": "Thai", "id": "Indonesian", "ms": "Malay", "ro": "Romanian",
	"bg": "Bulgarian", "hr": "Croatian", "sk": "Slovak", "sl": "Slovenian",
}

var StopWords = map[string]map[string]bool{
	"en": {
		"a": true, "about": true, "above": true, "after": true, "again": true, "against": true, "all": true,
		"am": true, "an": true, "and": true, "any": true, "are": true, "as": true, "at": true,
		"be": true, "because": true, "been": true, "before": true, "being": true, "below": true, "between": true,
		"both": true, "but": true, "by": true, "can": true, "could": true, "did": true, "do": true,
		"does": true, "doing": true, "down": true, "during": true, "each": true, "few": true, "for": true,
		"from": true, "further": true, "had": true, "has": true, "have": true, "having": true, "he": true,
		"her": true, "here": true, "hers": true, "herself": true, "him": true, "himself": true, "his": true,
		"how": true, "i": true, "if": true, "in": true, "into": true, "is": true, "it": true,
		"its": true, "itself": true, "just": true, "me": true, "more": true, "most": true, "my": true,
		"myself": true, "no": true, "nor": true, "not": true, "now": true, "of": true, "off": true,
		"on": true, "once": true, "only": true, "or": true, "other": true, "our": true, "ours": true,
		"ourselves": true, "out": true, "over": true, "own": true, "same": true, "she": true, "should": true,
		"so": true, "some": true, "such": true, "than": true, "that": true, "the": true, "their": true,
		"theirs": true, "them": true, "themselves": true, "then": true, "there": true, "these": true, "they": true,
		"this": true, "those": true, "through": true, "to": true, "too": true, "under": true, "until": true,
		"up": true, "very": true, "was": true, "we": true, "were": true, "what": true, "when": true,
		"where": true, "which": true, "while": true, "who": true, "whom": true, "why": true, "will": true,
		"with": true, "would": true, "you": true, "your": true, "yours": true, "yourself": true, "yourselves": true,
	},
	"es": {
		"a": true, "al": true, "algo": true, "algunas": true, "algunos": true, "ante": true, "antes": true,
		"como": true, "con": true, "contra": true, "cual": true, "cuando": true, "de": true, "del": true,
		"desde": true, "donde": true, "durante": true, "e": true, "el": true, "ella": true, "ellas": true,
		"ellos": true, "en": true, "entre": true, "era": true, "esa": true, "esas": true, "ese": true,
		"eso": true, "esos": true, "esta": true, "estado": true, "estar": true, "estas": true, "este": true,
		"esto": true, "estos": true, "fue": true, "fueron": true, "ha": true, "han": true, "hasta": true,
		"hay": true, "la": true, "las": true, "le": true, "les": true, "lo": true, "los": true,
		"me": true, "mi": true, "mis": true, "mucho": true, "muy": true, "nada": true, "ni": true,
		"no": true, "nos": true, "nosotros": true, "nuestra": true, "nuestras": true, "nuestro": true, "nuestros": true,
		"o": true, "otra": true, "otras": true, "otro": true, "otros": true, "para": true, "pero": true,
		"poco": true, "por": true, "porque": true, "que": true, "quien": true, "se": true, "sea": true,
		"si": true, "sido": true, "sin": true, "sobre": true, "solo": true, "somos": true, "son": true,
		"soy": true, "su": true, "sus": true, "tan": true, "te": true, "tengo": true, "ti": true,
		"tiene": true, "tienen": true, "todo": true, "todos": true, "tu": true, "tus": true, "un": true,
		"una": true, "unas": true, "uno": true, "unos": true, "usted": true, "ustedes": true, "y": true,
		"ya": true, "yo": true,
	},
	"fr": {
		"a": true, "ai": true, "aie": true, "aient": true, "aies": true, "ait": true, "as": true,
		"au": true, "aura": true, "aurai": true, "auraient": true, "aurais": true, "aurait": true, "auras": true,
		"aurez": true, "auriez": true, "aurions": true, "aurons": true, "auront": true, "aux": true, "avaient": true,
		"avais": true, "avait": true, "avec": true, "avez": true, "aviez": true, "avions": true, "avons": true,
		"ayant": true, "ayez": true, "ayons": true, "c": true, "ce": true, "ceci": true, "cela": true,
		"ces": true, "cet": true, "cette": true, "d": true, "dans": true, "de": true, "des": true,
		"du": true, "elle": true, "elles": true, "en": true, "es": true, "est": true, "et": true,
		"eu": true, "eue": true, "eues": true, "eurent": true, "eus": true, "eusse": true, "eussent": true,
		"eusses": true, "eussiez": true, "eussions": true, "eut": true, "eux": true, "furent": true, "fus": true,
		"fusse": true, "fussent": true, "fusses": true, "fussiez": true, "fussions": true, "fut": true, "il": true,
		"ils": true, "j": true, "je": true, "l": true, "la": true, "le": true, "les": true,
		"leur": true, "leurs": true, "lui": true, "m": true, "ma": true, "mais": true, "me": true,
		"mes": true, "moi": true, "mon": true, "n": true, "ne": true, "ni": true, "nos": true,
		"notre": true, "nous": true, "on": true, "ont": true, "ou": true, "par": true, "pas": true,
		"pour": true, "qu": true, "que": true, "qui": true, "s": true, "sa": true, "se": true,
		"sera": true, "serai": true, "seraient": true, "serais": true, "serait": true, "seras": true, "serez": true,
		"seriez": true, "serions": true, "serons": true, "seront": true, "ses": true, "soi": true, "soient": true,
		"sois": true, "soit": true, "sommes": true, "son": true, "sont": true, "soyez": true, "soyons": true,
		"su": true, "sur": true, "t": true, "ta": true, "te": true, "tes": true, "toi": true,
		"ton": true, "tu": true, "un": true, "une": true, "vos": true, "votre": true, "vous": true,
		"y": true,
	},
	"de": {
		"aber": true, "alle": true, "allem": true, "allen": true, "aller": true, "alles": true, "als": true,
		"also": true, "am": true, "an": true, "ander": true, "andere": true, "anderem": true, "anderen": true,
		"anderer": true, "anderes": true, "anders": true, "auch": true, "auf": true, "aus": true, "bei": true,
		"bin": true, "bis": true, "bist": true, "da": true, "damit": true, "dann": true, "der": true,
		"den": true, "des": true, "dem": true, "die": true, "dies": true, "diese": true, "dieselbe": true,
		"dieselben": true, "diesem": true, "diesen": true, "dieser": true, "dieses": true, "doch": true, "dort": true,
		"durch": true, "ein": true, "eine": true, "einem": true, "einen": true, "einer": true, "eines": true,
		"einig": true, "einige": true, "einigem": true, "einigen": true, "einiger": true, "einiges": true, "einmal": true,
		"er": true, "es": true, "etwas": true, "euch": true, "euer": true, "eure": true, "eurem": true,
		"euren": true, "eurer": true, "eures": true, "fur": true, "gegen": true, "gewesen": true, "hab": true,
		"habe": true, "haben": true, "hat": true, "hatte": true, "hatten": true, "hier": true, "hin": true,
		"hinter": true, "ich": true, "ihm": true, "ihn": true, "ihnen": true, "ihr": true, "ihre": true,
		"ihrem": true, "ihren": true, "ihrer": true, "ihres": true, "im": true, "in": true, "indem": true,
		"ins": true, "ist": true, "jede": true, "jedem": true, "jeden": true, "jeder": true, "jedes": true,
		"jene": true, "jenem": true, "jenen": true, "jener": true, "jenes": true, "jetzt": true, "kann": true,
		"kein": true, "keine": true, "keinem": true, "keinen": true, "keiner": true, "keines": true, "konnen": true,
		"konnte": true, "machen": true, "man": true, "manche": true, "manchem": true, "manchen": true, "mancher": true,
		"manches": true, "mein": true, "meine": true, "meinem": true, "meinen": true, "meiner": true, "meines": true,
		"mit": true, "muss": true, "musste": true, "nach": true, "nicht": true, "nichts": true, "noch": true,
		"nun": true, "nur": true, "ob": true, "oder": true, "ohne": true, "sehr": true, "sein": true,
		"seine": true, "seinem": true, "seinen": true, "seiner": true, "seines": true, "selbst": true, "sich": true,
		"sie": true, "sind": true, "so": true, "solche": true, "solchem": true, "solchen": true, "solcher": true,
		"solches": true, "soll": true, "sollte": true, "sondern": true, "sonst": true, "uber": true, "um": true,
		"und": true, "uns": true, "unser": true, "unsere": true, "unserem": true, "unseren": true, "unserer": true,
		"unseres": true, "unter": true, "viel": true, "vom": true, "von": true, "vor": true, "wahrend": true,
		"war": true, "waren": true, "warst": true, "was": true, "weg": true, "weil": true, "weiter": true,
		"welche": true, "welchem": true, "welchen": true, "welcher": true, "welches": true, "wenn": true, "werde": true,
		"werden": true, "wie": true, "wieder": true, "will": true, "wir": true, "wird": true, "wirst": true,
		"wo": true, "wollen": true, "wollte": true, "wurde": true, "wurden": true, "zu": true, "zum": true,
		"zur": true, "zwar": true, "zwischen": true,
	},
	"pt": {
		"a": true, "ao": true, "aos": true, "aquela": true, "aquelas": true, "aquele": true, "aqueles": true,
		"aquilo": true, "as": true, "ate": true, "com": true, "como": true, "da": true, "das": true,
		"de": true, "dela": true, "delas": true, "dele": true, "deles": true, "depois": true, "do": true,
		"dos": true, "e": true, "ela": true, "elas": true, "ele": true, "eles": true, "em": true,
		"entre": true, "era": true, "eram": true, "essa": true, "essas": true, "esse": true, "esses": true,
		"esta": true, "estamos": true, "estas": true, "estava": true, "estavam": true, "este": true, "esteja": true,
		"estejam": true, "estejamos": true, "estes": true, "esteve": true, "estive": true, "estivemos": true, "estiver": true,
		"estivera": true, "estiveram": true, "estiverem": true, "estivermos": true, "estivesse": true, "estivessem": true, "estou": true,
		"eu": true, "foi": true, "fomos": true, "for": true, "fora": true, "foram": true, "forem": true,
		"formos": true, "fosse": true, "fossem": true, "fui": true, "ha": true, "haja": true, "hajam": true,
		"hajamos": true, "havemos": true, "hei": true, "houve": true, "houvemos": true, "houver": true, "houvera": true,
		"houveram": true, "houverei": true, "houverem": true, "houveremos": true, "houveria": true, "houveriam": true, "houvermos": true,
		"houvesse": true, "houvessem": true, "isso": true, "isto": true, "ja": true, "lhe": true, "lhes": true,
		"mais": true, "mas": true, "me": true, "mesmo": true, "meu": true, "meus": true, "minha": true,
		"minhas": true, "muito": true, "na": true, "nas": true, "nao": true, "nem": true, "no": true,
		"nos": true, "nossa": true, "nossas": true, "nosso": true, "nossos": true, "num": true, "numa": true,
		"o": true, "os": true, "ou": true, "para": true, "pela": true, "pelas": true, "pelo": true,
		"pelos": true, "por": true, "qual": true, "quando": true, "que": true, "quem": true, "sao": true,
		"se": true, "seja": true, "sejam": true, "sejamos": true, "sem": true, "sera": true, "serao": true,
		"serei": true, "seremos": true, "seria": true, "seriam": true, "seu": true, "seus": true, "so": true,
		"somos": true, "sou": true, "sua": true, "suas": true, "tambem": true, "te": true, "tem": true,
		"temos": true, "tenha": true, "tenham": true, "tenhamos": true, "tenho": true, "terei": true, "teremos": true,
		"teria": true, "teriam": true, "teu": true, "teus": true, "teve": true, "tinha": true, "tinham": true,
		"tive": true, "tivemos": true, "tiver": true, "tivera": true, "tiveram": true, "tiverem": true, "tivermos": true,
		"tivesse": true, "tivessem": true, "tu": true, "tua": true, "tuas": true, "um": true, "uma": true,
		"voce": true, "voces": true, "vos": true,
	},
	"it": {
		"a": true, "abbia": true, "abbiamo": true, "abbiano": true, "abbiate": true, "ad": true, "adesso": true,
		"ai": true, "al": true, "alla": true, "alle": true, "allo": true, "allora": true, "altri": true,
		"altro": true, "anche": true, "ancora": true, "avemmo": true, "avendo": true, "avere": true, "avesse": true,
		"avessero": true, "avessi": true, "avessimo": true, "aveste": true, "avesti": true, "avete": true, "aveva": true,
		"avevamo": true, "avevano": true, "avevate": true, "avevi": true, "avevo": true, "avrai": true, "avranno": true,
		"avrebbe": true, "avrebbero": true, "avrei": true, "avremmo": true, "avremo": true, "avreste": true, "avresti": true,
		"avrete": true, "avro": true, "avuta": true, "avute": true, "avuti": true, "avuto": true, "c": true,
		"che": true, "chi": true, "ci": true, "cio": true, "come": true, "con": true, "contro": true,
		"cosa": true, "cui": true, "da": true, "dai": true, "dal": true, "dall": true, "dalla": true,
		"dalle": true, "dallo": true, "degli": true, "dei": true, "del": true, "dell": true, "della": true,
		"delle": true, "dello": true, "dentro": true, "di": true, "dopo": true, "dove": true, "e": true,
		"ebbe": true, "ebbero": true, "ebbi": true, "era": true, "erano": true, "eravamo": true, "eravate": true,
		"eri": true, "ero": true, "essendo": true, "fa": true, "faccia": true, "facciamo": true, "facciano": true,
		"facciate": true, "faccio": true, "facemmo": true, "facendo": true, "facesse": true, "facessero": true, "facessi": true,
		"facessimo": true, "faceste": true, "facesti": true, "faceva": true, "facevamo": true, "facevano": true, "facevate": true,
		"facevi": true, "facevo": true, "fai": true, "fanno": true, "farai": true, "faranno": true, "farebbe": true,
		"farebbero": true, "farei": true, "faremmo": true, "faremo": true, "fareste": true, "faresti": true, "farete": true,
		"faro": true, "fatto": true, "fece": true, "fecero": true, "feci": true, "fosse": true, "fossero": true,
		"fossi": true, "fossimo": true, "foste": true, "fosti": true, "fra": true, "fu": true, "fui": true,
		"fummo": true, "furono": true, "gli": true, "ha": true, "hai": true, "hanno": true, "ho": true,
		"i": true, "il": true, "in": true, "io": true, "l": true, "la": true, "le": true,
		"lei": true, "li": true, "lo": true, "loro": true, "lui": true, "ma": true, "me": true,
		"mi": true, "mia": true, "mie": true, "miei": true, "mio": true, "molto": true, "ne": true,
		"negli": true, "nei": true, "nel": true, "nell": true, "nella": true, "nelle": true, "nello": true,
		"no": true, "noi": true, "non": true, "nostra": true, "nostre": true, "nostri": true, "nostro": true,
		"o": true, "per": true, "perche": true, "piu": true, "poco": true, "poi": true, "quale": true,
		"quanta": true, "quante": true, "quanti": true, "quanto": true, "quella": true, "quelle": true, "quelli": true,
		"quello": true, "questa": true, "queste": true, "questi": true, "questo": true, "sara": true, "sarai": true,
		"saranno": true, "sarebbe": true, "sarebbero": true, "sarei": true, "saremmo": true, "saremo": true, "sareste": true,
		"saresti": true, "sarete": true, "saro": true, "se": true, "sei": true, "senza": true, "si": true,
		"sia": true, "siamo": true, "siano": true, "siate": true, "siete": true, "sono": true, "sopra": true,
		"sotto": true, "sta": true, "stai": true, "stando": true, "stanno": true, "stara": true, "starai": true,
		"staranno": true, "starebbe": true, "starebbero": true, "starei": true, "staremmo": true, "staremo": true, "stareste": true,
		"staresti": true, "starete": true, "staro": true, "stava": true, "stavamo": true, "stavano": true, "stavate": true,
		"stavi": true, "stavo": true, "stemmo": true, "stesse": true, "stessero": true, "stessi": true, "stessimo": true,
		"stesso": true, "steste": true, "stesti": true, "stette": true, "stettero": true, "stetti": true, "stia": true,
		"stiamo": true, "stiano": true, "stiate": true, "sto": true, "su": true, "sua": true, "sue": true,
		"suoi": true, "sul": true, "sull": true, "sulla": true, "sulle": true, "sullo": true, "suo": true,
		"te": true, "ti": true, "tra": true, "tu": true, "tua": true, "tue": true, "tuo": true,
		"tuoi": true, "tutti": true, "tutto": true, "un": true, "una": true, "uno": true, "vi": true,
		"voi": true, "vostra": true, "vostre": true, "vostri": true, "vostro": true,
	},
}

func GetStopWords(lang string) map[string]bool {
	if words, ok := StopWords[lang]; ok {
		return words
	}
	return StopWords["en"]
}

func IsStopWord(word, lang string) bool {
	words := GetStopWords(lang)
	return words[word]
}

func GetLanguageName(code string) string {
	if name, ok := Languages[code]; ok {
		return name
	}
	return "Unknown"
}

func IsLanguageSupported(code string) bool {
	_, ok := Languages[code]
	return ok
}

func GetSupportedLanguages() []string {
	var langs []string
	for code := range Languages {
		langs = append(langs, code)
	}
	return langs
}
