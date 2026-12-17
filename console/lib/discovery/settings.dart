import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'settings.video.dart';
import 'settings.audio.dart';
import 'settings.locate.dart';
import 'package:retrovibed/storage/api.scope.dart';
import 'package:retrovibed/audio/settings.audio.sink.dart';

class Settings extends StatelessWidget {
  const Settings({super.key});

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    return Column(
      mainAxisSize: MainAxisSize.min,
      spacing: defaults.spacing / 2.5,
      children: [
        ds.Heading(Text("discovery")),
        LocateSettings.future(
          context.apisettings.discovery.get(options: [context.authz.meta.request]),
          onChange: (v) => context.apisettings.discovery.create(v, options: [context.authz.meta.request]),
        ),
        ds.Heading(Text("video")),
        VideoSettings(),
        ds.Heading(Text("audio")),
        SettingsAudio(),
        ds.Heading(Text("speakers")),
        SettingsAudioSink(),
      ],
    );
  }
}
