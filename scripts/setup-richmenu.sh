#!/usr/bin/env bash
# LINE のリッチメニューを作成し、画像を登録して全ユーザーの既定にする。
# 使い方: LINE_BOT_CHANNEL_TOKEN=xxx scripts/setup-richmenu.sh
# DRY_RUN=1 を付けると、API を呼ばずに送信内容だけを表示する。
set -euo pipefail

image="$(cd "$(dirname "$0")/.." && pwd)/assets/richmenu.png"

# テキストは api/entity/menu_category.go と完全に一致させる
menu_json() {
  cat <<'JSON'
{
  "size": { "width": 2500, "height": 1686 },
  "selected": true,
  "name": "arumonogohan-menu",
  "chatBarText": "メニュー",
  "areas": [
    { "bounds": { "x": 0, "y": 0, "width": 1250, "height": 843 }, "action": { "type": "message", "text": "家庭の味🥢" } },
    { "bounds": { "x": 1250, "y": 0, "width": 1250, "height": 843 }, "action": { "type": "message", "text": "時短メニュー⏱️" } },
    { "bounds": { "x": 0, "y": 843, "width": 1250, "height": 843 }, "action": { "type": "message", "text": "さっぱりヘルシー🥗" } },
    { "bounds": { "x": 1250, "y": 843, "width": 1250, "height": 843 }, "action": { "type": "message", "text": "ガッツリメニュー🍖" } }
  ]
}
JSON
}

if [[ "${DRY_RUN:-}" == "1" ]]; then
  menu_json
  echo "image: $image" >&2
  exit 0
fi

: "${LINE_BOT_CHANNEL_TOKEN:?LINE_BOT_CHANNEL_TOKEN を設定してください}"
command -v jq >/dev/null || { echo "jq が必要です" >&2; exit 1; }

# トークンをコマンドライン引数 (ps で見える) に載せないため、ヘッダーはファイル記述子で渡す
line_api() {
  curl --fail-with-body --silent --show-error \
    --header @<(printf 'Authorization: Bearer %s\n' "$LINE_BOT_CHANNEL_TOKEN") "$@"
}

id=$(menu_json | line_api --header 'Content-Type: application/json' --data-binary @- \
  https://api.line.me/v2/bot/richmenu | jq -er '.richMenuId')
echo "作成しました: $id"

line_api --header 'Content-Type: image/png' --data-binary "@$image" \
  "https://api-data.line.me/v2/bot/richmenu/$id/content" >/dev/null
echo "画像を登録しました"

line_api --request POST "https://api.line.me/v2/bot/user/all/richmenu/$id" >/dev/null
echo "全ユーザーの既定メニューに設定しました"
