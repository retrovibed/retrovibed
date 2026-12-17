import 'dart:async' as async;

import 'package:fixnum/fixnum.dart' as fixnum;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/media/api.dev.dart' as mediafake;
import 'package:retrovibed/meta/meta.daemon.pb.dart' as meta;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'api.dart' as remote;

// a remote daemon mid-playback: announces a sync with a playing track and a few queued behind it
// as soon as it is listened to, then swallows what is sent. what the remote control tab shows
// when connected to a busy device.
class _PlayingRemoteControlSocket implements remote.RemoteControlSocket {
  final async.StreamController<remote.Stream> _incoming = async.StreamController();

  _PlayingRemoteControlSocket() {
    async.Future.microtask(
      () => _incoming.add(
        remote.Stream(
          sid: uuidx.v7(),
          vid: fixnum.Int64(1),
          sync: remote.Sync(
            library: meta.Daemon(hostname: "living-room.local"),
            token: "preview-token",
            capacity: 32,
            volume: 60,
            current: remote.messages.queue(mediafake.data.media(), sessionId: uuidx.min()),
            playback: remote.Playback(
              media: mediafake.data.media(),
              position: fixnum.Int64(61000),
              duration: fixnum.Int64(214000),
            ),
            queue: List.generate(
              4,
              (_) => remote.messages.queue(mediafake.data.media(), sessionId: uuidx.min()),
            ),
          ),
        ),
      ),
    );
  }

  @override
  async.Stream<remote.Stream> get messages => _incoming.stream;

  @override
  void send(remote.Stream msg) {}

  @override
  async.Future<void> close() => _incoming.close();
}

class remotecontrol {
  // a socket that never delivers and swallows what is sent, which is what a quiet network looks like.
  static async.Future<remote.RemoteControlSocket> listen({List<httpx.Option> options = const []}) {
    return async.Future.syncValue(remote.RemoteControlSocket.noop);
  }

  static async.Future<remote.RemoteControlSocket> connect({
    required String host,
    List<httpx.Option> options = const [],
  }) {
    return async.Future.syncValue(_PlayingRemoteControlSocket());
  }

  static remote.FnRemoteConnect connecting(async.Future<remote.RemoteControlSocket> pending) {
    return ({required host, options = const []}) => pending;
  }

  static remote.FnRemoteConnect failure(Object cause) {
    return ({required host, options = const []}) => async.Future.error(cause);
  }
}
