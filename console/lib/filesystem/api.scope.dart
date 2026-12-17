import 'package:material_ui/material_ui.dart';
import 'api.dart' as apid;
import 'api.dev.dart' as apifake;

class APIFilesystem {
  final apid.FnFilesystemSearch search;
  final apid.FnFilesystemCreate create;
  final apid.FnFilesystemMove move;
  final apid.FnFilesystemDelete delete;

  const APIFilesystem({
    this.search = apid.filesystem.search,
    this.create = apid.filesystem.create,
    this.move = apid.filesystem.move,
    this.delete = apid.filesystem.delete,
  });

  // every function defaults to its fake, so a test overrides only what it cares about.
  const APIFilesystem.fake({
    this.search = apifake.filesystem.search,
    this.create = apifake.filesystem.create,
    this.move = apifake.filesystem.move,
    this.delete = apifake.filesystem.delete,
  });
}

class ScopeFilesystem extends InheritedWidget {
  static const ScopeFilesystem real = ScopeFilesystem(api: APIFilesystem(), child: SizedBox());
  final APIFilesystem api;

  const ScopeFilesystem({required this.api, required super.child, super.key});

  //   ScopeFilesystem.fake(Browser(...), filesystem: APIFilesystem.fake(search: apifake.filesystem.empty))
  factory ScopeFilesystem.fake(
    Widget child, {
    Key? key,
    APIFilesystem filesystem = const APIFilesystem.fake(),
  }) {
    return ScopeFilesystem(key: key, api: filesystem, child: child);
  }

  @override
  bool updateShouldNotify(ScopeFilesystem old) => false;
}

extension APIFilesystemContext on BuildContext {
  // the nearest ScopeFilesystem, or the real calls. not a dependency of the calling widget, so its
  // legal from initState and callbacks.
  APIFilesystem get apifilesystem => getInheritedWidgetOfExactType<ScopeFilesystem>()?.api ?? ScopeFilesystem.real.api;
}
