import 'package:material_ui/material_ui.dart';
import 'package:flutter/widget_previews.dart';
import 'package:media_kit/media_kit.dart';
import 'package:retrovibed/library/api.dev.dart' as libraryfake;
import 'player.control.resume.dart';

Widget wrapper(Widget child) {
  return MaterialApp(home: Material(child: child));
}

// the resume bar as shown while playback is paused, tap it to call player.play().
@Preview(name: 'Player Control Resume', wrapper: wrapper)
Widget resume() {
  MediaKit.ensureInitialized();

  return PlayerControlResume(
    Player(configuration: PlayerConfiguration(title: 'preview')),
    libraryfake.known.zero(),
    ValueNotifier<bool>(true),
  );
}
