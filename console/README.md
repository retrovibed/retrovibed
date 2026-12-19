# console

frontend for a media management and publication application.

## previews

the preview app lists every widget preview found under `lib/`. the registry is generated and gitignored;
a committed stub (`preview/preview.registry.stub.dart`) is used unless `PREVIEW_REGISTRY=true` is defined.

```bash
dart run preview/autogen.dart
flutter run -t preview/main.dart --dart-define=PREVIEW_REGISTRY=true
```
