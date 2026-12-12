import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/downloads/downloading.scope.dart';
import 'package:retrovibed/media/api.dart' as api;

// circular icon displayed in the player controls while downloads are active. listens to the
// downloading notifier: hidden while the future is pending, or resolved empty, shown once it
// resolves to downloads.
class PlayerControlDownloading extends StatelessWidget {
  const PlayerControlDownloading({Key? key}) : super(key: key);

  @override
  Widget build(BuildContext context) {
    return ValueListenableBuilder<Future<List<api.Download>>>(
      valueListenable: context.downloading,
      builder: (context, pending, _) => FutureBuilder<List<api.Download>>(
        // a new future starts without data so the icon hides while it is pending.
        key: ObjectKey(pending),
        future: pending,
        builder: (context, snapshot) {
          final active = snapshot.connectionState == ConnectionState.done
              ? snapshot.data ?? const <api.Download>[]
              : const <api.Download>[];
          // AnimatedSize so the control bar eases closed instead of jumping.
          return AnimatedSize(
            duration: const Duration(milliseconds: 150),
            child: active.isEmpty ? const SizedBox.shrink() : _indicator(active),
          );
        },
      ),
    );
  }

  Widget _indicator(List<api.Download> active) {
    final total = active.fold<int>(0, (sum, d) => sum + d.bytes.toInt());
    final received = active.fold<int>(0, (sum, d) => sum + d.downloaded.toInt());
    final description = active.length == 1 ? active.first.media.description : "${active.length} downloads";

    return Tooltip(
      message: "downloading $description",
      child: Padding(
        padding: const EdgeInsets.all(8.0),
        child: SizedBox.square(
          dimension: 24,
          child: Stack(
            alignment: Alignment.center,
            children: [
              SizedBox.expand(
                child: CircularProgressIndicator(
                  strokeWidth: 2.0,
                  // indeterminate until the sizes are known.
                  value: total > 0 ? (received / total).clamp(0.0, 1.0) : null,
                ),
              ),
              const Icon(Icons.downloading, size: 14),
            ],
          ),
        ),
      ),
    );
  }
}
