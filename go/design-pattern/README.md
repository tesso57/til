# DESIGN PATTERNS

このレポジトリでは、さまざまなデザインパターンの実装例とその解釈を集めていきます。
デザインパターンとは、ソフトウェア開発におけるよく知られた設計上の解決策です。デザインパターンを広く知らしめた Erich Gama によれば、コード再利用には3つのレベルがあり、デザインパターンはその中間に位置するとされています。
低いレベルの再利用はクラスの再利用であり、高いレベルの再利用はフレームワークの利用です。コードの再利用は多くのメリットがありますが、再利用のレベルが高くなるほど、自由度や柔軟性が失われるリスクも伴います。
デザインパターンを学ぶことで、適切な粒度でコードを再利用する考え方を理解できるでしょう。

This repository collects implementations of various design patterns, along with my interpretations of them.
Design patterns are well-known solutions in software development. According to Erich Gama, one of the authors who popularized design patterns, there are three levels of code reuse, and design patterns sit in the middle.
At the lowest levels, code is reused through classes. At the highest level, it is reused through frameworks. Design patterns lie between these two levels. Code reuse has many benefits, but as the level of reuse increases, the risks of losing freedom and flexibility also increases.
By learning design patterns, you will develop an understanding of how to reuse code at an appropriate level of abstruction.

## 1. Factory Method Pattern

Factory Method Pattern を一言で表すと、**具体型の選択と生成を呼び出し側から隠すためのパターン**である。
ただし、Go で `NewXxx` 関数を使って具体型を選択する実装は、GoF の厳密な Factory Method Pattern というより、Factory Function / Simple Factory に近い。
GoF の Factory Method Pattern は、abstract class や継承を前提に、具体 `Creator` がどの `Product` を生成するかを決めるパターンである。一方で、Go には class や継承がないため、`NewStorage(dst)` のような Factory Function として表現する方が自然である。

### Factory Method Patternとは

Factory Method 的な設計の本質は、単にインスタンス生成を関数に切り出すことではない。
重要なのは、**どの具体型を使うかという選択の責務を、呼び出し側から分離すること**である。
たとえば、ファイルの保存先として GCS、S3、R2 を切り替えたい場合を考える。

```go
type StorageType string

const (
	GCS StorageType = "GCS"
	S3  StorageType = "S3"
	R2  StorageType = "R2"
)
```

このとき、保存処理の中に具体型の選択まで書いてしまうと、次のようになる。

```go
func save(file []byte, dst StorageType) error {
	switch dst {
	case GCS:
		gcs, err := NewGCS()
		if err != nil {
			return err
		}

		return gcs.Save(file)

	case S3:
		s3, err := NewS3()
		if err != nil {
			return err
		}

		return s3.Save(file)

	case R2:
		r2, err := NewR2()
		if err != nil {
			return err
		}

		return r2.Save(file)

	default:
		return fmt.Errorf("unsupported storage type: %s", dst)
	}
}
```

このコードでは、`save` 関数の中に「保存先の具体型を選ぶ処理」と「保存を実行する処理」が混ざっている。
保存先が増えるたびに `save` 関数を修正する必要があり、具体型の選択ロジックも呼び出し側に漏れている。
そこで、「保存機能を提供するもの」という観点で `Storage` interface を定義する。

```go
type Storage interface {
	Save(file []byte) error
}
```

そのうえで、具体型の選択と生成を `NewStorage` に集約する。

```go
func NewStorage(dst StorageType) (Storage, error) {
	switch dst {
	case GCS:
		return NewGCS()

	case S3:
		return NewS3()

	case R2:
		return NewR2()

	default:
		return nil, fmt.Errorf("unsupported storage type: %s", dst)
	}
}
```

すると、`save` 関数は次のように書ける。

```go
func save(file []byte, dst StorageType) error {
	storage, err := NewStorage(dst)
	if err != nil {
		return err
	}

	return storage.Save(file)
}
```

このリファクタリングによって、`save` 関数は GCS、S3、R2 という具体型を知らなくてよくなる。
`save` 関数が知っているのは、`Storage` interface に対して `Save` を呼べることだけである。
つまり、具体型の選択と生成は `NewStorage` に閉じ込められ、保存処理の実行は `Storage` interface に対して行われる。
この構造において、各要素の役割は次のようになる。

```text
Product
  Storage interface

ConcreteProduct
  GCSStorage
  S3Storage
  R2Storage

Factory
  NewStorage
```

### いつ使うべきか

Factory Method 的な設計は、次のような場面で有効である。

* 設定値や種別によって生成する具体型が変わる
* 呼び出し側に具体型を意識させたくない
* 新しい具体型を追加するときの修正範囲を狭くしたい
