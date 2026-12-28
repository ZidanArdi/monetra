# MONETRA Mobile (`apps/mobile`)

## Purpose
Cross-platform mobile client for MONETRA (`com.zidanardi.monetra`) built with Feature-first Clean Architecture and a minimal Premium Dark Fintech shell.

## Technology
- Flutter `3.47.5` / Dart `3.13.4`
- `flutter_riverpod` (`3.5.0`)
- `go_router` (`18.2.1`)
- Eclipse Temurin JDK `21` (configured via `flutter config --jdk-dir`)

## Configuration Contract
- `API_BASE_URL` (compile-time `--dart-define=API_BASE_URL=http://10.0.2.2:8080`, defined in `lib/app/config/app_config.dart`).
- Mobile communicates **only** with the Go Core API (`services/api`); it has no direct PostgreSQL, Redis, or Python AI service access.

## Run & Test Commands
```powershell
cd D:\Monetra\apps\mobile
flutter pub get
dart format --output=none --set-exit-if-changed lib test
flutter analyze
flutter test
flutter build apk --debug
```

## Known Blockers / Notes
- Android emulator execution is deferred in Sprint 1.
- On Windows 11, ensure `ANDROID_HOME=D:\Andro` is set in your session if running `sdkmanager` directly.
