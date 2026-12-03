# Kana-Kana Mobil (Expo + React Native + TypeScript)

Kana-Kana Go backend'i için istemci. Ekranlar: Google girişi, FSRS çalışma oturumu, deste/kart yönetimi,
sözlük + kanji, metin analizi (furigana/JLPT), profil/ayarlar, haftalık sıralama.

## Kurulum

```bash
npx create-expo-app@latest kana-app --template blank-typescript
cd kana-app

# Bu zip'teki App.tsx, src/ ve .env.example dosyalarını proje köküne kopyala (App.tsx'in üzerine yaz)

npx expo install @react-navigation/native @react-navigation/bottom-tabs @react-navigation/native-stack \
  react-native-screens react-native-safe-area-context react-native-gesture-handler \
  expo-secure-store expo-auth-session expo-crypto expo-web-browser expo-status-bar

cp .env.example .env     # değerleri doldur
npx expo start
```

`expo install` Expo SDK sürümüne uyumlu paket sürümlerini seçer.

## Backend'i çalıştırma

```bash
docker compose up -d postgres redis meilisearch
go run ./cmd/api --migrate && go run ./cmd/api
```

API adresi (`EXPO_PUBLIC_API_URL`): Android emülatör `http://10.0.2.2:8080`, iOS simülatör `http://localhost:8080`,
gerçek telefon için bilgisayarının LAN IP'si (telefon ve bilgisayar aynı ağda olmalı).

## Google girişi

Backend `id_token`'ın audience'ını `GOOGLE_CLIENT_ID` ile doğrular. Bu yüzden uygulamadaki Web client ID
backend'dekiyle aynı olmalı. Expo Go içinde Google OAuth'un yönlendirme ayarları zahmetlidir; hızlı test için
`__DEV__` modunda login ekranında "id_token yapıştır" alanı var. Üretim için development build (`npx expo run:android|ios`)
ve iOS/Android client ID'leri önerilir.

## Bilinen varsayımlar

- Deste yanıtı: `{ id, name, description, is_public }`. Kart yanıtı: `{ id, deck_id, front, back, media_url }`.
- `/v1/dictionary/search` `hits` ve `/v1/dictionary/{id}` alanları README'de yok. `src/api/normalize.ts`
  olası alan adlarını dener; gerçek şemana göre oradan düzenle.
- FCM push token kaydı (`PUT /v1/me/fcm-token`) bu sürümde yok; bildirimler için development build ve
  `expo-notifications`/Firebase kurulumu gerekir. Ayar ekranı yalnızca tercihleri kaydeder.
