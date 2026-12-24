// Package demo は架空のサンプルデータを定義する。実在の人物や企業とは関係がない。
package demo

type Data struct {
	Jobs       []Job
	Candidates []Candidate
}

type Job struct {
	Key, Title, Description, Status string
	Requirements                    []Requirement
}

type Requirement struct{ Kind, Text string }

type Candidate struct {
	Name, Summary string
	Skills        []string
	Experiences   []Experience
	Application   Application
	Matches       []Match
}

// Experience の End が空の場合は在職中を表す。
type Experience struct{ Company, Role, Start, End, Description string }

type Application struct{ Job, Status, Source, Reason, DecidedOn string }

// Match の Items は求人の要件と同じ順に並べる。
type Match struct {
	Job   string
	Items []Item
}

type Item struct{ Verdict, Evidence string }

const (
	Backend = "backend"
	Senior  = "senior"
	QA      = "qa"
)

func met(e string) Item   { return Item{"met", e} }
func unmet(e string) Item { return Item{"unmet", e} }

var unknown = Item{Verdict: "unknown"}

func senior(items ...Item) []Match { return []Match{{Senior, items}} }

func Sample() Data {
	return Data{
		Jobs: []Job{
			{Backend, "バックエンドエンジニア", "自社サービスのAPIを開発します。", "open", []Requirement{
				{"must", "Goでの開発3年以上"},
				{"must", "AWSの運用経験"},
				{"must", "チームマネジメント経験"},
				{"want", "ビジネスレベルの日本語"},
			}},
			{Senior, "シニアバックエンドエンジニア", "新規SaaSの設計と開発を中心となって進めます。", "open", []Requirement{
				{"must", "Goでの開発3年以上"},
				{"must", "AWSの運用経験"},
				{"must", "チームリードの経験"},
				{"want", "SaaSプロダクトの開発経験"},
			}},
			{QA, "QAエンジニア", "テストの設計と自動化を担当します。", "closed", []Requirement{
				{"must", "テスト設計の経験"},
				{"must", "テスト自動化の経験"},
				{"want", "Goでの開発経験"},
			}},
		},
		Candidates: []Candidate{
			// 選考中・内定
			{"佐藤 美咲", "SaaSのバックエンド開発を担当。", []string{"Go", "AWS", "MySQL"},
				[]Experience{{"A社（業務SaaS）", "テックリード", "2020-04", "", "GoでSaaSのAPIを設計・開発。AWSの本番環境を運用。4名のチームをリード。"}},
				Application{Senior, "first_interview", "media", "", ""},
				senior(met("GoでSaaSのAPIを設計・開発"), met("AWSの本番環境を運用"), met("4名のチームをリード"), met("GoでSaaSのAPIを設計・開発"))},
			{"伊藤 航", "業務システムのAPI開発が中心。", []string{"Go", "AWS"},
				[]Experience{{"B社（受発注システム）", "バックエンドエンジニア", "2021-10", "", "Goで受発注APIを開発。ECSとRDSを運用。"}},
				Application{Senior, "screening", "agent", "", ""},
				senior(met("Goで受発注APIを開発"), met("ECSとRDSを運用"), unknown, unknown)},
			{"高橋 由紀", "開発チームのマネージャー。", []string{"Go", "AWS", "Terraform"},
				[]Experience{{"C社（決済サービス）", "エンジニアリングマネージャー", "2019-04", "", "Goで決済APIを開発。AWS環境をTerraformで運用。6名の評価と育成を担当。社内外の調整を日本語で実施。"}},
				Application{Backend, "offer", "referral", "", "2026-11-20"},
				[]Match{{Backend, []Item{met("Goで決済APIを開発"), met("AWS環境をTerraformで運用"), met("6名の評価と育成を担当"), met("社内外の調整を日本語で実施")}}}},
			{"渡辺 直樹", "Web開発の経験が豊富。", []string{"Go", "MySQL", "AWS", "Ruby"},
				[]Experience{
					{"P社（Webサービス）", "バックエンドエンジニア", "2021-04", "", "GoでAPIを設計・開発。ECSで本番環境を運用。"},
					{"Q社（Web制作）", "Webエンジニア", "2018-04", "2021-03", "RubyでWebアプリを開発・運用。"},
				},
				Application{Backend, "screening", "media", "", ""},
				[]Match{{Backend, []Item{met("GoでAPIを設計・開発"), met("ECSで本番環境を運用"), unknown, unknown}}}},

			// タレントプール
			{"田中 葵", "前回の応募後にチームリードを経験。", []string{"Go", "AWS", "Docker"},
				[]Experience{
					{"D社（課金SaaS）", "リードエンジニア", "2026-07", "", "GoでSaaSの課金基盤を開発。5名のチームをリード。"},
					{"D社（課金SaaS）", "バックエンドエンジニア", "2021-04", "2026-06", "GoでSaaSのAPIを開発。AWSのECS環境を運用。"},
				},
				Application{Backend, "pooled", "agent", "マネジメント経験が不足していたため", "2026-06-15"},
				senior(met("GoでSaaSのAPIを開発"), met("AWSのECS環境を運用"), met("5名のチームをリード"), met("GoでSaaSの課金基盤を開発"))},
			{"鈴木 悠斗", "テスト自動化にも強いバックエンドエンジニア。", []string{"Go", "AWS", "Playwright"},
				[]Experience{{"E社（開発ツール）", "ソフトウェアエンジニア", "2020-10", "", "Goで社内ツールとテスト基盤を開発。AWS上のCI環境を構築・運用。"}},
				Application{QA, "pooled", "media", "ほかの候補者で採用枠が埋まったため", "2026-09-10"},
				senior(met("Goで社内ツールとテスト基盤を開発"), met("AWS上のCI環境を構築・運用"), unknown, unknown)},
			{"中村 彩花", "専門性を重視するバックエンドエンジニア。", []string{"Go", "AWS", "PostgreSQL"},
				[]Experience{{"F社（検索サービス）", "シニアエンジニア", "2018-04", "", "Goで検索APIを開発。AWSの監視と障害対応を担当。チームリードの経験はなく、技術面の支援に専念。"}},
				Application{Backend, "pooled", "media", "マネジメントを希望していなかったため", "2026-05-20"},
				senior(met("Goで検索APIを開発"), met("AWSの監視と障害対応を担当"), unmet("チームリードの経験はなく"), unknown)},
			{"小林 千尋", "SaaSの開発経験が長い。", []string{"Go", "AWS", "Kubernetes"},
				[]Experience{{"G社（勤怠SaaS）", "バックエンドエンジニア", "2019-07", "", "Goで勤怠SaaSを開発。EKSの運用を担当。リード業務は未経験。"}},
				Application{Backend, "pooled", "referral", "マネジメント経験が不足していたため", "2026-08-03"},
				senior(met("Goで勤怠SaaSを開発"), met("EKSの運用を担当"), unmet("リード業務は未経験"), met("Goで勤怠SaaSを開発"))},
			{"加藤 大地", "Javaチームのリーダー。", []string{"Java", "AWS", "Go"},
				[]Experience{{"H社（物流システム）", "チームリーダー", "2017-04", "", "Javaで物流システムを開発し、7名のチームをリード。AWSへの移行と運用を担当。Goは学習を始めて半年。"}},
				Application{Backend, "pooled", "agent", "Goの経験が不足していたため", "2026-07-08"},
				senior(unmet("Goは学習を始めて半年"), met("AWSへの移行と運用を担当"), met("7名のチームをリード"), unknown)},
			{"吉田 里奈", "オンプレミス環境での開発が中心。", []string{"Go", "Linux", "MySQL"},
				[]Experience{{"I社（動画配信）", "開発リーダー", "2018-10", "", "Goで配信基盤を開発し、4名の開発チームをリード。自社データセンターで運用し、AWSの利用経験はなし。"}},
				Application{Backend, "pooled", "media", "AWSの経験が不足していたため", "2026-04-17"},
				senior(met("Goで配信基盤を開発"), unmet("AWSの利用経験はなし"), met("4名の開発チームをリード"), unknown)},
			{"山田 拓海", "SaaS開発チームのリーダー。", []string{"Go", "gRPC", "MySQL"},
				[]Experience{{"J社（予約SaaS）", "テックリード", "2019-01", "", "Goで予約管理SaaSを開発。3名のチームをリード。"}},
				Application{QA, "pooled", "agent", "QA職への志向と合わなかったため", "2026-09-02"},
				senior(met("Goで予約管理SaaSを開発"), unknown, met("3名のチームをリード"), met("Goで予約管理SaaSを開発"))},
			{"佐々木 遥", "フロントエンドから転向中。", []string{"TypeScript", "Vue"},
				[]Experience{{"K社（ECサイト）", "フロントエンドリーダー", "2020-04", "", "Vueで管理画面を開発。5名のチームをリード。Goの実務経験はなし。インフラは別チームが担当し、AWSの運用経験はなし。"}},
				Application{Backend, "pooled", "media", "バックエンドの経験が不足していたため", "2026-03-25"},
				senior(unmet("Goの実務経験はなし"), unmet("AWSの運用経験はなし"), met("5名のチームをリード"), unknown)},
			{"山口 亮介", "Goでの受託開発を担当。", []string{"Go", "Docker"},
				[]Experience{{"L社（受託開発）", "エンジニア", "2021-01", "", "Goで複数の受託開発を担当。"}},
				Application{Backend, "pooled", "media", "経歴書の記載が少なく判断できなかったため", "2026-06-29"},
				senior(met("Goで複数の受託開発を担当"), unknown, unknown, unknown)},
			{"松本 恵", "インフラの運用が専門。", []string{"AWS", "Terraform"},
				[]Experience{{"M社（インフラ運用）", "インフラエンジニア", "2019-04", "", "AWSの設計と運用を担当。アプリケーション開発の経験はなし。チームリードは未経験。"}},
				Application{Backend, "pooled", "agent", "開発の経験が不足していたため", "2026-05-11"},
				senior(unmet("アプリケーション開発の経験はなし"), met("AWSの設計と運用を担当"), unmet("チームリードは未経験"), unknown)},
			{"井上 和也", "サーバーサイド開発とAWS運用を担当。", []string{"AWS", "Python"},
				[]Experience{{"N社（Webサービス）", "サーバーサイドエンジニア", "2020-07", "", "サーバーサイドの開発を担当。AWSのLambdaとRDSを運用。"}},
				Application{QA, "pooled", "referral", "テスト設計の経験が不足していたため", "2026-08-21"},
				senior(unknown, met("AWSのLambdaとRDSを運用"), unknown, unknown)},
			{"木村 奈々", "手動テストの経験が中心。", []string{"テスト設計"},
				[]Experience{{"O社（品質検証）", "テストエンジニア", "2022-04", "", "手動テストの設計と実施を担当。開発とインフラの実務経験はなし。チームリードは未経験。"}},
				Application{QA, "pooled", "media", "テスト自動化の経験が不足していたため", "2026-09-14"},
				senior(unmet("開発とインフラの実務経験はなし"), unmet("開発とインフラの実務経験はなし"), unmet("チームリードは未経験"), unknown)},
		},
	}
}
