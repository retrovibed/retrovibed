import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/env.dart' as env;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/retrovibed.dart' as retro;
import 'package:flutter/services.dart';
import 'package:retrovibed/library.dart' hide Media;
import 'package:stream_transform/stream_transform.dart';
import 'package:media_kit/media_kit.dart';
import 'package:language_code/language_code.dart';
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/langcodex.dart' as langcodex;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/debug.dart' as debug;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/library.dart' as libmedia;
import 'package:retrovibed/lucene/queryer.controller.dart' show QueryController;
import 'api.dart' as api;
import 'play.queue.dart' as playqueue;

// The surface RemoteControlListener needs from a Playlist, extracted so it
// can depend on this instead of the real widget/native player directly -
// tests substitute a plain-Dart fake instead of mounting a real Playlist.
abstract class PlaylistControl {
  // no-op sentinel for "no Playlist ancestor" - same null-object pattern
  // remote.RemoteControlSocket.noop already establishes, so callers never
  // need to null-check.
  static final PlaylistControl zero = _ZeroPlaylistControl();

  playqueue.PlayQueue get queue;
  void maybeNext(playqueue.PlayableMedia m);
  void next();
  void previous();
  void playOrPause();
  Duration get position;
  Duration get duration;
  // live position ticks, same stream a local tracer would listen to -
  // lets RemoteControlListener echo position/duration without polling.
  Stream<Duration> get positionStream;
  void seek(Duration position);
  ValueNotifier<double> get volume;
  Future<void> setVolume(double volume);
  ValueNotifier<bool> get playing;
}

class _ZeroPlaylistControl implements PlaylistControl {
  @override
  final playqueue.PlayQueue queue = playqueue.PlayQueue();
  @override
  final ValueNotifier<double> volume = ValueNotifier(0.0);
  @override
  final ValueNotifier<bool> playing = ValueNotifier(false);
  @override
  Duration get position => Duration.zero;
  @override
  Duration get duration => Duration.zero;
  @override
  Stream<Duration> get positionStream => const Stream.empty();
  @override
  void maybeNext(playqueue.PlayableMedia m) {}
  @override
  void next() {}
  @override
  void previous() {}
  @override
  void playOrPause() {}
  @override
  void seek(Duration position) {}
  @override
  Future<void> setVolume(double volume) async {}
}

class Playlist extends StatefulWidget {
  static void tracer(
    BuildContext ctx,
    api.MediaSearchRequest q,
    String hid,
    playqueue.PlayableMedia m,
    Duration watched,
    Duration pos,
    Duration dur,
  ) {
    if (m.traced) return; // dont double count traced media.
    libmedia.recent
        .record(
          libmedia.RecentRecordRequest(
            media: api.Media(id: m.current.id),
            position: ds.Int64(pos.inMilliseconds),
            duration: ds.Int64(dur.inMilliseconds),
            query: q,
            mimetype: mimex.category([m.current.mimetype]),
          ),
          options: [ctx.authz.meta.request],
        )
        .then((v) {})
        .catchError((cause) {
          print(
            "failed to record watch event ${pos}/${dur} - ${q} - ${cause}",
          );
        })
        .ignore();

    libmedia.recent
        .history(
          libmedia.WatchHistoryRecordRequest(
            record: libmedia.WatchHistoryRecord(
              id: hid,
              mediaId: m.current.id,
              duration: ds.Int64(watched.inMilliseconds),
            ),
          ),
          options: [ctx.authz.meta.request],
        )
        .then((v) {
          print(
            "recorded watch history ${hid}/${m.current.id}/${watched}",
          );
        })
        .catchError((cause) {
          print(
            "failed to record watch history ${hid}/${m}/${watched} - ${cause}",
          );
        })
        .ignore();
  }

  static void _noop(
    BuildContext ctx,
    api.MediaSearchRequest q,
    String historyId,
    playqueue.PlayableMedia m,
    Duration watched,
    Duration pos,
    Duration dur,
  ) {}

  final Widget child;
  // historyId/watched: per-playback watch-history heartbeat data — historyId
  // is a stable identifier minted once when the content id first appears,
  // watched is the client-accumulated total time actually played for this
  // playback.
  final void Function(
    BuildContext ctx,
    api.MediaSearchRequest query,
    String historyId,
    playqueue.PlayableMedia m,
    Duration watched,
    Duration position,
    Duration duration,
  )
  tracing;

  Playlist(this.child, {Key? key, this.tracing = _noop}) : super(key: key);

  static _PlaylistState? of(BuildContext context) {
    return context.findAncestorStateOfType<_PlaylistState>();
  }

  @override
  State<Playlist> createState() => _PlaylistState();

  static Future<void> file(BuildContext context, String path) {
    print("opening ${path}");

    return of(context)?.player.open(Media(path)).catchError((
          cause,
        ) {
          print("failed ${path} - ${cause}");
          return Future.error(cause);
        }) ??
        Future.value();
  }

  static Widget wrap(
    Widget Function(BuildContext context, _PlaylistState s) b,
  ) {
    return ds.build(
      (context) {
        final _PlaylistState? current = Playlist.of(context);
        // if we don't have a playlist ancestor thats a bug.
        assert(current != null);
        final s = current!;
        final defaults = ds.Defaults.of(context);
        return debug.Lifecycle(
          message: "playlist shortcuts",
          ds.Shortcuts(
            ValueListenableBuilder<playqueue.PlayableMedia?>(
              valueListenable: s.current,
              builder: (context, _, __) => b(context, s),
            ),
            enabled: defaults.desktop,
            bindings: {
              const SingleActivator(LogicalKeyboardKey.escape): (
                const Text('play/pause'),
                () {
                  // when we're dealing with audio content opening the search overlay
                  // shouldnt pause playback.
                  if (mimex.isAudio(s.current.value?.current.mimetype ?? mimex.binary)) {
                    print("shortcut: play/pause (esc) -  audio");
                    s.overlay.value = !s.overlay.value;
                    s.player.play();
                  } else {
                    print("shortcut: play/pause (esc) - non-audio");
                    s.player.playOrPause();
                  }

                  return KeyEventResult.handled;
                },
              ),
              const SingleActivator(LogicalKeyboardKey.pause): (
                const Text('pause'),
                () {
                  print("shortcut: pause");
                  s.player.playOrPause();
                  return KeyEventResult.handled;
                },
              ),
              const SingleActivator(control: true, LogicalKeyboardKey.arrowRight): (
                const Text('seek forward 10s'),
                () {
                  final pos = s.player.state.position + const Duration(seconds: 10);
                  print("shortcut: seek forward -> ${pos}");
                  s.player.seek(pos);
                  return KeyEventResult.handled;
                },
              ),
              const SingleActivator(control: true, LogicalKeyboardKey.arrowLeft): (
                const Text('seek backward 10s'),
                () {
                  final pos = s.player.state.position - const Duration(seconds: 10);
                  final clamped = pos < Duration.zero ? Duration.zero : pos;
                  print("shortcut: seek backward -> ${clamped}");
                  s.player.seek(clamped);
                  return KeyEventResult.handled;
                },
              ),
              const SingleActivator(control: true, LogicalKeyboardKey.arrowUp): (
                const Text('volume up'),
                () {
                  final vol = (s.player.state.volume + 5.0).clamp(0.0, 100.0);
                  print("shortcut: volume up -> ${vol}");
                  s.player.setVolume(vol);
                  return KeyEventResult.handled;
                },
              ),
              const SingleActivator(
                control: true,
                LogicalKeyboardKey.arrowDown,
              ): (
                const Text('volume down'),
                () {
                  final vol = (s.player.state.volume - 5.0).clamp(0.0, 100.0);
                  print("shortcut: volume down -> ${vol}");
                  s.player.setVolume(vol);
                  return KeyEventResult.handled;
                },
              ),
              const SingleActivator(control: true, LogicalKeyboardKey.keyM): (
                const Text('mute'),
                () {
                  final vol = s.player.state.volume > 0 ? 0.0 : 100.0;
                  print("shortcut: mute -> ${vol}");
                  s.player.setVolume(vol);
                  return KeyEventResult.handled;
                },
              ),
              const SingleActivator(control: true, LogicalKeyboardKey.keyN): (
                const Text('next'),
                () {
                  print("shortcut: next");
                  s.next();
                  return KeyEventResult.handled;
                },
              ),
              const SingleActivator(control: true, LogicalKeyboardKey.keyP): (
                const Text('previous'),
                () {
                  print("shortcut: previous");
                  s.previous();
                  return KeyEventResult.handled;
                },
              ),
              const SingleActivator(control: true, LogicalKeyboardKey.keyF): (
                const Text('fullscreen'),
                () {
                  print("shortcut: fullscreen");
                  ds.Full.of(context)?.toggle();
                  return KeyEventResult.handled;
                },
              ),
            },
          ),
        );
      },
    );
  }
}

class _PlaylistState extends State<Playlist> with ds.Stateful, ds.LoadingState implements PlaylistControl {
  final playqueue.PlayQueue _queue = playqueue.PlayQueue();
  final Player player = Player(
    configuration: PlayerConfiguration(
      title: 'retrovibed',
      // the default only reports errors, verbose includes the network/tls (ffmpeg) detail needed to
      // diagnose a failure to open media. printed by the video screen when playback logging is enabled.
      logLevel: env.boolean(env.vars.PlaybackLogging) ? MPVLogLevel.v : MPVLogLevel.error,
    ),
  );
  // PlaylistControl's view of volume/playing - kept in sync with the real
  // player via the subscriptions set up in initState, exposed as
  // ValueNotifiers (read via .value, observe via .addListener) to match how
  // current/queue.revision are already exposed below.
  @override
  final ValueNotifier<double> volume = ValueNotifier(0.0);
  @override
  final ValueNotifier<bool> playing = ValueNotifier(false);
  playqueue.RangeFn autoqueue = playqueue.search;
  final TextEditingController controller = QueryController();
  final FocusNode playerfocus = FocusNode(
    debugLabel: 'playlist.player.focus',
    onKeyEvent: (node, event) {
      return KeyEventResult.ignored;
    },
  );
  final FocusNode searchfocus = FocusNode(debugLabel: 'playlist.search.focus');
  final FocusScopeNode _selffocus = FocusScopeNode(
    debugLabel: 'playlist.focus',
  );
  ValueNotifier<api.MediaSearchState> search = ValueNotifier(
    api.MediaSearchState(
      next: api.media.request(limit: 32, mimetypes: mimex.of(mimex.icoaudio)),
    ),
  );
  final ValueNotifier<bool> overlay = ValueNotifier<bool>(true);
  // guards the player.stream.playing listener during _advance()/_reverse():
  // both can still fall back to Player.open(), which emits a transient
  // playing:false->true blip while (re)loading a track - suppress reacting
  // to that noise and resync once from the real, settled state afterward.
  bool _transitioning = false;

  // watch history heartbeat state, shared with remote/connect.dart via
  // WatchHistoryTracker.
  final WatchHistoryTracker _history = WatchHistoryTracker();

  Known get known => _queue.current.value.known;
  ValueNotifier<playqueue.PlayableMedia?> get current => _queue.current;
  @override
  playqueue.PlayQueue get queue => _queue;
  @override
  Duration get position => player.state.position;
  @override
  Duration get duration => player.state.duration;
  @override
  Stream<Duration> get positionStream => player.stream.position;
  @override
  void seek(Duration position) => player.seek(position);
  @override
  void playOrPause() => player.playOrPause();
  @override
  Future<void> setVolume(double volume) => player.setVolume(volume);

  ValueNotifier<meta.Daemon>? _endpoint;

  void _onEndpointChanged() => _trust(_endpoint?.value.hostname ?? httpx.host());

  // mpv verifies certificates and daemons serve media over a self-signed one. the go trust-on-first-use
  // pool (tls.d) validates the certificate host presents and hands back a PEM file mpv can trust.
  void _trust(String host) {
    final native = player.platform;
    if (native is! NativePlayer || host.isEmpty) return;

    retro
        .tls_certificate(host)
        .then((pem) {
          if (pem.isEmpty) throw "no certificate available for ${host}";
          return native.setProperty('tls-ca-file', pem).then((_) => pem);
        })
        .then((pem) {
          print("tls-ca-file property set ${host} ${pem}");
        })
        .catchError((cause) {
          print("tls-ca-file property failed to set ${cause}");
        });
  }

  @override
  void initState() {
    super.initState();

    if (player.platform is NativePlayer) {
      final native = player.platform as NativePlayer;
      // Instructs libmpv to drop late frames at VO layer to keep audio in sync
      // this is the default of the mpv cli application.
      native
          .setProperty('framedrop', 'vo')
          .then((_) {
            print("framedrop property set");
          })
          .catchError((cause) {
            print("framedrop property failed to set ${cause}");
          });

      // the media is served by the active daemon, trust its certificate now and whenever the active daemon changes.
      _trust(httpx.host());
      _endpoint = context.endpoint.watch;
      _endpoint?.addListener(_onEndpointChanged);
    }

    volume.value = player.state.volume;
    playing.value = player.state.playing;
    player.stream.volume.listen((v) => volume.value = v);
    player.stream.playing.listen((p) => playing.value = p);

    search.addListener(() {
      setState(() {
        autoqueue = switch (mimex.category(search.value.next.mimetypes)) {
          mimex.audio => playqueue.acoustic,
          _ => playqueue.search,
        };
      });
    });

    player.stream.tracks.listen((track) {
      final current = LanguageCode.code;
      final audio = track.audio.firstWhere((t) {
        return langcodex.match(current, t.language ?? "");
      }, orElse: AudioTrack.auto);

      final subtitles = audio.id != AudioTrack.auto().id
          ? SubtitleTrack.no()
          : track.subtitle.firstWhere((t) {
              return langcodex.match(current, t.language ?? "");
            }, orElse: SubtitleTrack.auto);
      player.setAudioTrack(audio);
      player.setSubtitleTrack(subtitles);

      // print(
      //   "current: ${current} ${LanguageCode.locale} ${LanguageCode.code.englishName}",
      // );
      // print("audio: ${audio.id} ${audio.language} ${audio.title} -- ${audio}");
      // print(
      //   "subtitles: ${subtitles.id} ${subtitles.language} ${subtitles.title} -- ${subtitles}",
      // );
    });

    player.stream.position.throttle(const Duration(seconds: 3), trailing: true).listen((pos) {
      final id = known.id;
      final m = _queue.current.value;
      if (id == uuidx.min() || m == null) return;

      // tick even while paused so the timestamp advances without crediting time.
      final record = _history.tick(id, playing: player.state.playing);
      // don't send watch events/history while paused or idle.
      if (!player.state.playing) return;

      widget.tracing(context, m.request, record.id, m, _history.watched, pos, player.state.duration);
    });

    player.stream.completed.listen((completed) {
      if (!completed) return;

      debugPrint(
        "advancing through playlist ${player.state.playlist.medias.length}",
      );
      completed ? next() : player.pause();
    });

    // _swap() (play.queue.dart) removes the blip for in-queue advances at the
    // source; _transitioning (set around _advance()/_reverse()) suppresses the
    // remaining open() call sites (reverse(), and the first track of a freshly
    // reset queue) where stream.playing still emits a transient false->true
    // pair while the track is being (re)loaded.
    player.stream.playing.listen((playing) {
      if (_transitioning) return;
      // eof-reached emits playing:false just before completed:true; the
      // completed listener is about to advance, so don't flash the overlay.
      if (!playing && player.state.completed) return;
      _applyPlaying(playing);
    });
  }

  void _applyPlaying(bool playing) {
    final defaults = ds.Defaults.of(context);
    final focus = playing || defaults.mobile ? playerfocus : searchfocus;
    debugPrint("playlist.playing: ${playing} - ${focus}");
    focus.requestFocus();
    overlay.value = !playing;
  }

  void setPlaylist(
    api.MediaSearchRequest q,
    api.Media current,
    playqueue.RangeFn autoqueue, {
    Duration pos = const Duration(milliseconds: 0),
  }) {
    setState(() {
      this.autoqueue = autoqueue;
      _queue.reset(
        autoqueue(
          q,
          _queue,
          options: () => [context.authz.meta.request],
        ),
        current,
        q,
        pos: pos,
      );
      search.value..next = q;
      controller.text = q.query;
    });
    next();
  }

  // jump start playback if its not already running, otherwise just ignore.
  void maybeNext(playqueue.PlayableMedia m) {
    // only used for remote control, which traces playback itself; traced media
    // is skipped by the local tracer so its request is never recorded.
    assert(m.traced, "maybeNext is remote-only, media must be marked traced");
    print(
      "maybe next initiated: ${player.state.playing} ${_queue.previous} | ${known.description} - ${_queue.pos} | ${_queue.upcoming}",
    );

    _queue.push(m);

    if (player.state.playing) return;

    _advance().whenComplete(() {
      print(
        "next completed: ${_queue.previous} | ${known.description} | ${_queue.upcoming}",
      );
    });
  }

  void next() {
    print(
      "next initiated: ${_queue.previous} | ${known.description} - ${_queue.pos} | ${_queue.upcoming}",
    );
    _advance().whenComplete(() {
      print(
        "next completed: ${_queue.previous} | ${known.description} | ${_queue.upcoming}",
      );
    });
  }

  void previous() {
    print(
      "previous initiated: ${_queue.previous} | ${known.description} | ${_queue.upcoming}",
    );
    _reverse().then((m) {
      print(
        "previous completed: ${_queue.previous} | ${known.description} | ${_queue.upcoming}",
      );
    });
  }

  Future<playqueue.PlayableMedia?> _reverse() {
    _transitioning = true;
    return context.authz.meta.bearer
        .then((auth) => _queue.reverse(auth, player))
        .then((m) {
          if (m != null) setState(() {});
          return m;
        })
        .whenComplete(() {
          _transitioning = false;
          _applyPlaying(player.state.playing);
        });
  }

  Future<playqueue.PlayableMedia?> _advance() {
    _transitioning = true;
    return context.authz.meta.bearer
        .then((auth) => _queue.advance(auth, player))
        .then((m) {
          if (m != null) setState(() {});
          return m;
        })
        .whenComplete(() {
          _transitioning = false;
          _applyPlaying(player.state.playing);
        });
  }

  @override
  void dispose() {
    _endpoint?.removeListener(_onEndpointChanged);
    super.dispose();
    player.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return FocusScope(
      node: _selffocus,
      child: widget.child,
    );
  }
}
