import 'dart:async';
import 'dart:io';
import 'package:path/path.dart' as p;
import 'package:retrovibed/caching.dart' as fscache;

// GatedStorage persists which gates have been acknowledged and announces changes.
// reads and writes are synchronous, [watch] only reports changes (pair it with [get] for the current value).
class GatedStorage {
  static const String _prefix = 'gated';

  final bool Function(String id) _read;
  final void Function(String id, bool v) _write;
  final void Function() _clear;
  // id == null means every id was cleared.
  final StreamController<({String? id, bool value})> _events = StreamController.broadcast(sync: true);

  GatedStorage._(this._read, this._write, this._clear);

  static fscache.Dir defaultdir() {
    return fscache.Dir(Directory(p.join(fscache.global().cache, _prefix)));
  }

  factory GatedStorage.fs([fscache.Dir? dir]) {
    final fs = dir ?? defaultdir();
    return GatedStorage._(
      (id) => fs.maybe<bool>(id, () => false),
      (id, v) => fs.write<bool>(id, v),
      fs.clear,
    );
  }

  factory GatedStorage.memory([Map<String, bool> initial = const {}]) {
    final Map<String, bool> state = Map<String, bool>.of(initial);
    return GatedStorage._(
      (id) => state[id] ?? false,
      (id, v) => state[id] = v,
      state.clear,
    );
  }

  bool get(String id) => _read(id);

  void set(String id, bool v) {
    _write(id, v);
    _announce((id: id, value: v));
  }

  void clear() {
    _clear();
    _announce((id: null, value: false));
  }

  // changes to [id], a clear reads as false.
  Stream<bool> watch(String id) {
    return _events.stream.where((e) => e.id == null || e.id == id).map((e) => e.value);
  }

  void dispose() => _events.close();

  void _announce(({String? id, bool value}) event) {
    // writes can land after the owning scope is gone (e.g. an async callback), they just have no audience.
    if (_events.isClosed) return;
    _events.add(event);
  }
}
