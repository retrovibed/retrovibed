import 'package:flutter/foundation.dart';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'api.dart' as remote;

// A position/duration gauge paired with a draggable seek slider, meant to
// occupy its own row. Modeled on PlayerControlVolume's original inline
// slider layout (see player.control.volume.dart): there is no absolute-seek
// message, only a relative one (remote.messages.seek(offsetMs, ...)), so
// dragging computes the delta between the drop position and the daemon's
// last-known position, same as volume computes a delta against its own
// last-known value.
class PlayerControlPlayback extends StatefulWidget {
  final remote.RemoteControlSocket socket;
  final String sessionId;
  final ValueListenable<remote.Playback> current;
  final EdgeInsets? padding;

  const PlayerControlPlayback({
    Key? key,
    required this.socket,
    required this.sessionId,
    required this.current,
    this.padding,
  }) : super(key: key);

  @override
  State<PlayerControlPlayback> createState() => _State();
}

class _State extends State<PlayerControlPlayback> with ds.Stateful, ds.LoadingState {
  // overrides widget.current while a drag is in progress, since the slider's
  // displayed position is otherwise driven by the daemon's echoed position,
  // which would make it lag behind the pointer until the round trip returns.
  double? _dragging;

  @override
  Widget build(BuildContext context) {
    return ValueListenableBuilder<remote.Playback>(
      valueListenable: widget.current,
      builder: (context, playback, _) {
        final durationMs = playback.duration.toInt();
        final hasDuration = durationMs > 0;
        final position = (_dragging ?? playback.position.toDouble()).clamp(
          0.0,
          hasDuration ? durationMs.toDouble() : 0.0,
        );

        return Padding(
          padding: widget.padding ?? EdgeInsets.zero,
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Expanded(
                child: Slider(
                  value: position,
                  min: 0,
                  max: hasDuration ? durationMs.toDouble() : 1.0,
                  onChanged: !hasDuration ? null : (v) => setState(() => _dragging = v),
                  onChangeEnd: !hasDuration
                      ? null
                      : (v) {
                          final delta = (v - widget.current.value.position.toDouble()).round();
                          widget.socket.send(remote.messages.seek(delta, sessionId: widget.sessionId));
                          Future.delayed(const Duration(milliseconds: 1000), () {
                            setState(() => _dragging = null);
                          });
                        },
                ),
              ),
              ds.Duration.elapsed(Duration(milliseconds: (durationMs - position).round())),
            ],
          ),
        );
      },
    );
  }
}
