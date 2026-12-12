# スライドの見た目を変える

スライドの見た目は、原稿と同じ場所にある `style.css` で決まります。この文書は、その `style.css` の書き換え方をまとめたものです。

LLM に書き換えを頼むときは、この文書と `style.css` を一緒に渡してください。

英語版は [style.en.md](./style.en.md) にあります。食い違いがあるときは、この文書 (style.ja.md) が正しい内容です。

## 基本

- `style.css` がなければ、blank が最初のコンパイルで生成します。中身はデフォルトの見た目です
- 値を書き換えるか、末尾にルールを書き足して、コンパイルし直すと見た目が変わります
- `style.css` はふつうの CSS です。blank だけの書き方はありません
- ページは高さ 1080px の固定サイズで組まれ、ウィンドウに合わせて全体が拡大・縮小されます。幅は `aspect-ratio` で決まります (16:9 なら 1920px)
  - 大きさは、この 1080px の高さを基準に `px` か `em` で書きます
- ページ送りなどの動きに要るスタイルは blank に組み込まれています。`style.css` を書き損じても、動きは壊れません
- デフォルトに戻したいときは、`style.css` を消してコンパイルし直します
- 原稿と同じ名前の CSS ファイル (`article.md` なら `article.css`) があれば、その原稿には `style.css` の代わりにそちらが使われます。同じ場所の原稿のうち、1つだけ見た目を変えたいときに使います
  - このとき `style.css` は読まれません。`style.css` を写してから書き換えてください

## よく変える値

`style.css` の先頭に、よく変える値がまとまっています。

| プロパティ | 意味 |
|---|---|
| `--font-family` | 本文のフォント |
| `--font-family-code` | コードのフォント |
| `--font-size` | 本文の文字の大きさ。見出しなどはこの値からの比で決まる |
| `--color-text` | 文字の色 |
| `--color-background` | 背景の色 |
| `--color-accent` | 強調の色 (リンク、太字、リストの記号) |
| `--color-muted` | 控えめな文字の色 (引用、打ち消し線、ページ番号) |
| `--color-border` | 線の色 (表、引用、水平線) |
| `--color-code-background` | コードの背景の色 |
| `--slide-padding` | ページの内側の余白 |
| `--column-gap` | カラムどうしの間隔 |

色は、`:root` に `mode: light` 用、`[data-mode="dark"]` に `mode: dark` 用を書きます。

## 書き方の例

```css
/* 斜体を、色を変えるだけの強調にする */
em { color: crimson; font-style: normal; }

/* 箇条書きの行間を広げる */
li { margin-block: 0.5em; }

/* タイトルページの見出しを大きくする */
.slide.title h1 { font-size: 160px; }

/* 見出しだけのページに背景色を付ける */
.slide.heading-only { background: #0969da; color: #fff; }

/* 本文を、見出しのすぐ下から始める (既定は上下の中央) */
.slide-body { justify-content: start; }

/* QR コードを大きくして、下の URL を消す */
.qr-code { width: 480px; height: 480px; }
.qr-url { display: none; }

/* ページ番号を消す */
.page-number { display: none; }
```

本文の左右の位置は、`style.css` ではなくフロントマターの `justify-content` で変えます。

## HTML の構造

```html
<html lang="ja" data-mode="light">
<body>
  <main class="deck">
    <!-- 見出しと本文のページ -->
    <section class="slide" id="1">
      <div class="slide-inner">
        <div class="slide-header">見出し</div>
        <div class="slide-body"><div class="slide-content">本文</div></div>
      </div>
    </section>
    <!-- カラムのあるページ -->
    <section class="slide columns" id="2">
      <div class="slide-inner">
        <div class="slide-header">カラム指定より前</div>
        <div class="slide-columns">
          <div class="column">...</div>
          <div class="column">...</div>
        </div>
      </div>
    </section>
  </main>
  <div class="page-number">2 / 12</div>
</body>
</html>
```

## クラス

| クラス | 付く場所 |
|---|---|
| `.slide` | 各ページ |
| `.slide.title` | タイトルページ (`<!-- title -->` を付けたページ) |
| `.slide.heading-only` | 見出しだけのページ |
| `.slide.empty` | 空のページ (`.` や `_` だけのページ) |
| `.slide.columns` | カラムのあるページ |
| `.slide-inner` | ページの中身の全体 |
| `.slide-header` | ページの上部に置く部分 (先頭の見出し。カラムのあるページでは、カラム指定より前の全体) |
| `.slide-body` | 本文の領域 |
| `.slide-content` | 本文のかたまり |
| `.slide-columns` | カラムを並べる入れ物 |
| `.column` | 各カラム |
| `.image-only` | 画像だけの本文 (`.slide-body`) やカラム (`.column`) |
| `.spacer` | `.` や `_` の行から作られる空き |
| `.qr` `.qr-code` `.qr-url` | QR コードのまとまり、QR コードの画像、その下の URL |
| `.page-number` | ページ番号 |

ページごとに違う見た目にするときは、ページの番号が `id` になっているのを使えます (`.slide[id="3"]`)。ただし、ページを足したり消したりすると番号がずれます。

## できないこと

- `style.css` の中身は HTML に埋め込まれますが、`url()` で参照した画像やフォントは埋め込まれません。`@import` も同じです
- 原稿の中から、ページや要素ごとにクラスを付ける書き方はありません
