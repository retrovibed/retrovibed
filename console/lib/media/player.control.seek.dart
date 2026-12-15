import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import './playlist.dart' as internal;

class PlayerControlSeek extends StatelessWidget {
  final Duration offset;
  final IconData icon;
  final String help;

  const PlayerControlSeek._({
    Key? key,
    required this.offset,
    required this.icon,
    required this.help,
  }) : super(key: key);

  factory PlayerControlSeek.forward({
    Key? key,
    Duration step = const Duration(seconds: 10),
  }) {
    return PlayerControlSeek._(
      key: key,
      offset: step,
      icon: Icons.fast_forward_rounded,
      help: "seek forward ${step.inSeconds}s on the remote device",
    );
  }

  factory PlayerControlSeek.backward({
    Key? key,
    Duration step = const Duration(seconds: 10),
  }) {
    return PlayerControlSeek._(
      key: key,
      offset: -step,
      icon: Icons.fast_rewind_rounded,
      help: "seek backward ${step.inSeconds}s on the remote device",
    );
  }

  @override
  Widget build(BuildContext context) {
    return ds.LoadingIconButton(
      onPressed: () async {
        final control = internal.Playlist.of(context);
        if (control == null) {
          return;
        }
        control.seek(control.position + offset);
      },
      icon: Icon(icon),
      tooltip: help,
      help: ds.Hint(Text(help)),
    );
  }
}
