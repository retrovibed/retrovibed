import 'dart:async';
import 'dart:collection';

import 'package:flutter/foundation.dart';
import 'package:media_kit/media_kit.dart' as mediakit;
import 'package:retrovibed/media.dart';
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/httpx.dart' as httpx;
import 'api.dart' as api;

// StreamIterator.cancel() on an iterator whose stream never emitted any
// item hangs a *later, unrelated* StreamIterator's moveNext() call under
// flutter_test - see notes-streamiterator-cancel-bug.md at the repo root.
// This wraps StreamIterator and skips the underlying cancel() unless at
// least one item was actually emitted, sidestepping the poisoning while
// behaving identically otherwise.
class SafeStreamIterator<T> {
  final StreamIterator<T> _it;
  bool _hasData = false;

  SafeStreamIterator(Stream<T> stream) : _it = StreamIterator(stream);

  Future<bool> moveNext() async {
    final has = await _it.moveNext();
    if (has) _hasData = true;
    return has;
  }

  T get current => _it.current;

  Future<void> cancel() {
    if (!_hasData) return Future.value();
    return _it.cancel();
  }
}

class RingBuffer<T> {
  final ListQueue<T> _queue;
  final int capacity;

  RingBuffer(this.capacity) : assert(capacity > 0), _queue = ListQueue<T>(capacity);

  int get length => _queue.length;
  bool get isEmpty => _queue.isEmpty;
  bool get isFull => _queue.length == capacity;

  List<T> toList() {
    return _queue.toList();
  }

  void insert(T? element) {
    if (element == null) return;
    if (isFull) {
      _queue.removeFirst();
    }
    _queue.addLast(element);
  }

  T? remove() {
    if (isEmpty) {
      return null;
    }
    return _queue.removeLast();
  }

  T? peek() {
    return _queue.lastOrNull;
  }

  void clear() {
    _queue.clear();
  }

  void removeWhere(bool Function(T) test) {
    _queue.removeWhere(test);
  }
}

class PlayQueue {
  // current/pos/recent are read lazily from inside range()'s async generator
  // body - never synchronously at the point search()/random()/acoustic() are
  // called, since reset() (which seeds current) doesn't run until after
  // autoqueue(...) has already returned its Stream object.
  final ValueNotifier<PlayableMedia?> current = ValueNotifier(null);
  final RingBuffer<PlayableMedia> _upcoming = RingBuffer(128);
  final RingBuffer<PlayableMedia> _previous = RingBuffer(128);
  StreamIterator<PlayableMedia> _stream = StreamIterator(Stream.empty());
  final ValueNotifier<int> revision = ValueNotifier(0);

  int get upcoming => _upcoming.length;
  int get previous => _previous.length;
  int get capacity => _upcoming.capacity;

  List<PlayableMedia> get queued => _upcoming.toList();

  Known get known => current.value.known;
  Duration get pos => current.value?.pos ?? Duration.zero;

  // oldest -> newest, ending with the currently playing track (if any) - so
  // recent.last is always "what's playing right now", with no separate
  // current/seed parameter needed wherever this feeds an exclusion list.
  List<PlayableMedia> get recent => [
    ..._previous.toList(),
    if (current.value != null) current.value!,
  ];

  void reset(
    Stream<PlayableMedia> stream,
    Media media,
    api.MediaSearchRequest request, {
    Duration pos = const Duration(milliseconds: 0),
  }) {
    _stream = StreamIterator(stream);
    _upcoming.clear();
    _previous.clear();
    current.value = PlayableMedia(
      media,
      pos: pos,
      profileId: uuidx.min(),
      sessionId: uuidx.min(),
      request: request.deepCopy(),
    );
    revision.value++;
  }

  Future<PlayableMedia?> advance(String auth, mediakit.Player player) async {
    PlayableMedia? m = _upcoming.remove();
    if (m == null) {
      final hasNext = await _stream.moveNext();
      m = hasNext ? _stream.current : null;
    }

    if (m == null) {
      print("end of media reached");
      return null;
    }

    try {
      await _swap(player, m.playable(auth));
      // skips the push when the outgoing and incoming track are the same -
      // notably true for the very first advance after reset(), since the
      // seed media and the stream's first (re-fetched) item share an id.
      if (current.value?.current.id != m.current.id) {
        _previous.insert(current.value);
      }
      current.value = m;
      return m;
    } catch (cause) {
      print("unable to pull next media from playlist $cause");
      return null;
    }
  }

  // swaps the currently loaded track for [next], preferring mpv's own
  // playlist over Player.open()'s stop()/reopen cycle - stop() unconditionally
  // emits a playing:false->true blip on stream.playing that looks
  // indistinguishable from a user pause, which is what flashes the search
  // overlay back into view on every track change (see playlist.dart's
  // player.stream.playing listener). add()+next() advance mpv's playlist in
  // place instead, which never touches the pause state.
  Future<void> _swap(mediakit.Player player, mediakit.Media next) async {
    // mpv's playlist starts empty and only becomes non-empty once something's
    // been opened into it - swapping against an empty playlist doesn't work
    // (Player.next() no-ops when there's nothing to advance past), so the
    // very first track goes through a full open().
    if (player.state.playlist.medias.isEmpty) {
      await player.open(next);
      return;
    }

    final prev = player.state.playlist.index;
    await player.add(next);
    await player.next();
    // keep mpv's own playlist bounded to just the current track - history is
    // already tracked in [_previous]; letting mpv's internal playlist grow
    // unbounded across a long-lived queue would leak memory.
    await player.remove(prev);
  }

  void push(PlayableMedia media) {
    _upcoming.insert(media);
    revision.value++;
  }

  void remove(String id) {
    _upcoming.removeWhere((m) => m.current.id == id);
    revision.value++;
  }

  Future<PlayableMedia?> reverse(String auth, mediakit.Player player) async {
    final prev = _previous.remove();
    if (prev == null) return null;
    // unlike advance()'s _swap(), we can't reuse mpv's native
    // playlist-previous here: _swap() prunes the outgoing track from mpv's
    // own playlist as soon as we move off of it, so by the time the user
    // goes back the previous entry no longer exists there and has to be
    // reopened directly.
    await player.open(prev.playable(auth));
    _upcoming.insert(current.value);
    current.value = prev;
    return current.value;
  }
}

class PlayableMedia {
  final api.MediaSearchRequest request;
  final Media current;
  final Duration pos;
  // provenance carried through from a remote enqueue (Stream.profile_id /
  // Stream.session_id) - uuidx.min() (nil sentinel) at call sites with no
  // remote-control provenance (search taps, autoqueue/range() fills).
  final String profileId;
  final String sessionId;
  // whether this media is already traced elsewhere
  // (e.g. by the remote controller) and shouldn't
  // be recorded locally, typically all local media
  // is recorded and remote playback isnt.
  final bool traced;

  const PlayableMedia(
    this.current, {
    this.pos = const Duration(milliseconds: 0),
    required this.profileId,
    required this.sessionId,
    this.traced = false,
    required this.request,
  });

  Known get known => Known(
    id: current.id,
    description: current.description,
    image: current.image,
  );

  mediakit.Media playable(String auth) {
    return mediakit.Media(
      api.media.download_uri(current.id),
      extras: Map.of(<String, String>{
        "id": current.id,
        "title": current.description,
      }),
      start: pos,
      httpHeaders: <String, String>{"Authorization": auth},
    );
  }
}

extension PlayableMediaNullable on PlayableMedia? {
  Known get known =>
      this?.known ??
      Known(
        id: uuidx.min(),
      );
}

enum Signal {
  Stop,
  Delay,
  Ok,
}

Stream<PlayableMedia> range(
  MediaSearchRequest req,
  PlayQueue queue, {
  List<httpx.Option> Function() options = httpx.Request.empty,
  api.FnMediaSearch search = api.media.search,
  api.FnMediaFind random = api.media.random,
  Duration backoff = const Duration(seconds: 2),
}) async* {
  // snapshot of the request the playlist was started from. req is the live
  // search state which the UX keeps mutating, taken before the first await
  // since the body of an async* runs lazily.
  final origin = req.deepCopy();
  final playable = queue.current.value;

  MediaSearchResponse i = await search(req, options: options());

  // the anchor (queue.current) is always yielded directly below, using the
  // Media + position already known to the queue - it doesn't need to be
  // present in the search results. when it is present, skip it here so it
  // isn't yielded twice.
  final anchor = playable?.current.id ?? uuidx.min();
  final idx = i.items.indexWhere((m) => m.id == anchor);
  final initial = idx == -1 ? i.items : i.items.sublist(idx + 1);

  if (playable != null) {
    yield PlayableMedia(
      playable.current,
      pos: queue.pos,
      profileId: uuidx.min(),
      sessionId: uuidx.min(),
      request: origin,
    );
  }

  for (var m in initial) {
    yield PlayableMedia(m, profileId: uuidx.min(), sessionId: uuidx.min(), request: origin);
  }

  while (i.items.length == i.next.limit.toInt()) {
    i = await search(i.next, options: options());
    for (var m in i.items) {
      yield PlayableMedia(m, profileId: uuidx.min(), sessionId: uuidx.min(), request: origin);
    }
    i.next..offset += 1;
  }

  // at this point we've run out of content from the provided search.
  // lets play random content. using things like the mimetypes from
  // from the initial request. we'll eventually add in more coherent
  // results to keep a trend going.
  //
  // this branch is meant to run indefinitely for long-lived queues, so a
  // transient failure (network blip, expired token) must not be allowed to
  // close the stream permanently - retry after a short delay instead of
  // letting the exception propagate out of the generator.
  while (true) {
    i.next.excluded
      ..clear()
      ..addAll(queue.recent.map((m) => m.current.id));
    final (v, signal) = await random(i.next, options: options())
        .then<(api.MediaFindResponse, Signal)>(
          (v) => (v, Signal.Ok),
        )
        .catchError(
          (cause) => (api.MediaFindResponse(), Signal.Stop),
          test: httpx.ErrorsTest.notimplemented,
        )
        .catchError((cause) {
          print("range(): fallback failed, retrying: $cause");
          return Future.delayed(backoff).then((_) => (api.MediaFindResponse(), Signal.Delay));
        });
    switch (signal) {
      case Signal.Ok:
        yield PlayableMedia(v.media, profileId: uuidx.min(), sessionId: uuidx.min(), request: origin);
      case Signal.Delay:
        continue;
      case Signal.Stop:
        return;
    }
  }
}

typedef RangeFn =
    Stream<PlayableMedia> Function(
      MediaSearchRequest req,
      PlayQueue queue, {
      List<httpx.Option> Function() options,
    });

Stream<PlayableMedia> search(
  MediaSearchRequest req,
  PlayQueue queue, {
  List<httpx.Option> Function() options = httpx.Request.empty,
}) {
  return range(req, queue, options: options, random: api.media.random);
}

Stream<PlayableMedia> random(
  MediaSearchRequest req,
  PlayQueue queue, {
  List<httpx.Option> Function() options = httpx.Request.empty,
}) {
  return range(
    req,
    queue,
    options: options,
    search: api.media.emptysearch,
    random: api.media.random,
  );
}

Stream<PlayableMedia> acoustic(
  MediaSearchRequest req,
  PlayQueue queue, {
  List<httpx.Option> Function() options = httpx.Request.empty,
}) {
  return range(
    req,
    queue,
    options: options,
    search: api.media.emptysearch,
    random: api.media.acoustic,
  );
}
