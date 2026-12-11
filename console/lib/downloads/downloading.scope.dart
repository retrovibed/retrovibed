import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/media/api.dart' as api;

typedef DownloadingNotifier = ValueNotifier<Future<List<api.Download>>>;

// exposes the downloads queue notifier to descendants so it doesn't have to be threaded through every
// constructor. writers assign a new future to refresh the queue, DownloadQueue listens and reloads.
class DownloadingScope extends InheritedWidget {
  final DownloadingNotifier downloading;

  const DownloadingScope({
    super.key,
    required this.downloading,
    required super.child,
  });

  // deliberately not a dependency: the notifier is owned by the scope's creator and its identity is stable,
  // consumers listen to the notifier itself. this also keeps the lookup legal from initState and callbacks.
  static DownloadingNotifier of(BuildContext context) {
    final scope = context.getInheritedWidgetOfExactType<DownloadingScope>();
    assert(scope != null, 'no DownloadingScope found in context');
    return scope!.downloading;
  }

  @override
  bool updateShouldNotify(DownloadingScope old) => downloading != old.downloading;
}

extension DownloadingContext on BuildContext {
  DownloadingNotifier get downloading => DownloadingScope.of(this);
}
