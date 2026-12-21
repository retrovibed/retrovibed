import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:media_kit/media_kit.dart'; // Provides [Player], [Media], [Playlist] etc.
import 'package:media_kit_video/media_kit_video.dart';
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/debug.dart' as debug;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/env.dart' as env;
import './playlist.dart' as internal;
import './player.control.previous.dart';
import './player.control.next.dart';
import './player.control.title.dart';
import './player.control.settings.dart';
import './player.control.filedrop.dart';
import './player.control.downloading.dart';
import './player.control.stream.dart';
import './player.control.fullscreen.dart';
import './player.control.resume.dart';
import './player.control.seek.dart';
import './player.control.shuffle.dart';

class VideoScreen extends StatefulWidget {
  final Widget child;
  final Player player;
  final FocusNode focus;
  final ValueNotifier<bool> overlay;
  const VideoScreen(this.child, this.player, this.focus, this.overlay, {Key? key}) : super(key: key);

  static _VideoState? of(BuildContext context) {
    return context.findAncestorStateOfType<_VideoState>();
  }

  @override
  State<VideoScreen> createState() => _VideoState(player);
}

class _VideoState extends State<VideoScreen> with ds.Stateful<VideoScreen>, ds.LoadingState<VideoScreen> {
  FocusScopeNode _selffocus = FocusScopeNode(
    debugLabel: "focus.video.player.scope",
  );
  final controller;
  late final StreamSubscription<Tracks> subtracks;
  late final StreamSubscription<String> suberrors;
  late final StreamSubscription<bool> subplaying;
  final ValueNotifier<Widget> errors = ValueNotifier<Widget>(ds.Cause.zero);
  // Stable list so MaterialDesktopVideoControlsThemeData identity doesn't
  // change on every setState, which would cause VideoControlsThemeDataInjector
  // to deactivate mid-frame and abort Impeller on macOS.
  List<Widget> _controls = const [];

  _VideoState(Player player)
    : controller = VideoController(
        player,
        configuration: VideoControllerConfiguration(
          // allow environmental overrides.
          hwdec: env.string([env.vars.PlaybackHardwareDecodeMode], fallback: ''),
          enableHardwareAcceleration: env.boolean(env.vars.PlaybackHardwareAcceleration, fallback: true),
        ),
      );

  void add(Media m) {
    widget.player.add(m).then((v) {
      widget.player.next();
    });
  }

  @override
  void initState() {
    super.initState();

    subtracks = widget.player.stream.tracks.listen((state) {
      setState(() {});
    });

    if (env.boolean(env.vars.PlaybackLogging)) {
      widget.player.stream.log.listen((log) => print(log));
    }

    suberrors = widget.player.stream.error.listen((err) {
      if (env.boolean(env.vars.PlaybackLogging)) {
        print("playback error: $err | playing: ${widget.player.state.playlist.medias.map((m) => m.uri).toList()}");
      }
      errors.value = ds.errors.cause.unknown(
        err,
        onTap: () => errors.value = ds.Cause.zero,
        decoration: ds.errors.decorations.info,
      );
    });

    subplaying = widget.player.stream.playing.listen((playing) {
      if (playing) errors.value = ds.Cause.zero;
    });
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final defaults = ds.Defaults.of(context);
    final plist = internal.Playlist.of(context)!;
    _controls = [
      PlayerControlShuffle(plist.current),
      PlayerControlPrevious(),
      PlayerControlSeek.backward(),
      MaterialPlayOrPauseButton(),
      PlayerControlSeek.forward(),
      PlayerControlNext(),
      MaterialDesktopVolumeButton(),
      SizedBox.square(dimension: defaults.spacing),
      Expanded(child: PlayerControlTitle(plist.current)),
      SizedBox.square(dimension: defaults.spacing),
      MaterialPositionIndicator(),
      SizedBox.square(dimension: defaults.spacing),
      PlayerControlSettings(widget.player),
      SizedBox.square(dimension: defaults.spacing),
      PlayerControlFiledrop(widget.player),
      SizedBox.square(dimension: defaults.spacing),
      PlayerControlDownloading(),
      if (context.developer.debug) PlayerControlStream(widget.player),
      if (context.developer.debug) SizedBox.square(dimension: defaults.spacing),
      PlayerControlFullscreen(widget.player),
    ];
  }

  @override
  void dispose() {
    subtracks.cancel();
    suberrors.cancel();
    subplaying.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return debug.Lifecycle(
      message: "player lifecycle",
      ds.build(
        (context) {
          final theme = Theme.of(context);
          final defaults = ds.Defaults.of(context);
          final plist = internal.Playlist.of(context)!;
          final current = plist.known;
          final compact = defaults.isCompact;

          return FocusScope(
            node: _selffocus,
            child: Stack(
              fit: StackFit.passthrough,
              children: [
                debug.Lifecycle(
                  message: "video controls theme",
                  MaterialDesktopVideoControlsTheme(
                    normal: MaterialDesktopVideoControlsThemeData(
                      modifyVolumeOnScroll: false,
                      bottomButtonBar: _controls,
                      keyboardShortcuts: {},
                    ),
                    fullscreen: MaterialDesktopVideoControlsThemeData(
                      modifyVolumeOnScroll: false,
                      bottomButtonBar: _controls,
                      keyboardShortcuts: {},
                    ),
                    child: ValueListenableBuilder<Widget>(
                      valueListenable: errors,
                      builder: (context, error, child) => ds.loading.Guard(cause: error, child!),
                      child: Video(focusNode: widget.focus, controller: controller),
                    ),
                  ),
                ),
                ValueListenableBuilder<bool>(
                  valueListenable: widget.overlay,
                  builder: (context, overlay, child) => Visibility(
                    maintainState: true,
                    maintainFocusability: true,
                    visible: overlay,
                    child: child!,
                  ),
                  child: Column(
                    mainAxisSize: MainAxisSize.max,
                    mainAxisAlignment: MainAxisAlignment.start,
                    verticalDirection: compact ? VerticalDirection.up : VerticalDirection.down,
                    children: [
                      Expanded(
                        child: DecoratedBox(
                          decoration: BoxDecoration(
                            color: theme.scaffoldBackgroundColor.withValues(
                              // TODO: make opacity configurable because people have
                              // personal preferences....
                              // alpha: defaults.opaque.a,
                              alpha: 1.0,
                            ),
                          ),
                          child: widget.child,
                        ),
                      ),
                      Visibility(
                        visible: !uuidx.isMin(uuidx.fromString(current.id)),
                        child: PlayerControlResume(widget.player, current, widget.overlay),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          );
        },
      ),
    );
  }
}
