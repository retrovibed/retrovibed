import 'package:material_ui/material_ui.dart';
import 'storage.dart';

// GatedScope owns the [Storage] for everything below it, see [GatedContext].
class GatedScope extends StatefulWidget {
  final Widget child;
  // builds the storage once, when the scope mounts. defaults to the filesystem backed storage.
  final Storage Function() create;

  const GatedScope(this.child, {super.key, this.create = Storage.fs});

  @override
  State<GatedScope> createState() => _GatedScopeState();
}

class _GatedScopeState extends State<GatedScope> {
  Storage? _storage;

  @override
  void initState() {
    super.initState();
    _storage = widget.create();
  }

  @override
  void dispose() {
    _storage?.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return _GatedInherited(storage: _storage!, child: widget.child);
  }
}

class _GatedInherited extends InheritedWidget {
  final Storage storage;
  const _GatedInherited({required this.storage, required super.child});

  // the storage identity is stable for the life of the scope, consumers subscribe through [Storage.watch].
  @override
  bool updateShouldNotify(_GatedInherited old) => storage != old.storage;
}

extension GatedContext on BuildContext {
  // deliberately not a dependency: legal from initState and callbacks, use watch to follow changes.
  Storage get gated {
    final scope = getInheritedWidgetOfExactType<_GatedInherited>();
    assert(scope != null, 'context.gated called with no GatedScope ancestor');
    return scope!.storage;
  }
}
