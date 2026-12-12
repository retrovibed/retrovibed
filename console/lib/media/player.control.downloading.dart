import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/downloads/downloading.scope.dart';
import 'package:retrovibed/media/api.dart' as api;

// circular icon displayed in the player controls while downloads are active. listens to the
// current download, the one furthest along: hidden while there is none, shown with live progress while there is.
class PlayerControlDownloading extends StatelessWidget {
  const PlayerControlDownloading({Key? key}) : super(key: key);

  @override
  Widget build(BuildContext context) {
    return ValueListenableBuilder<api.Download>(
      valueListenable: context.downloading.current,
      // AnimatedSize so the control bar eases closed instead of jumping.
      builder: (context, current, _) => AnimatedSize(
        duration: const Duration(milliseconds: 150),
        child: api.download.isEmpty(current) ? const SizedBox.shrink() : _indicator(current),
      ),
    );
  }

  Widget _indicator(api.Download current) {
    final total = current.bytes.toInt();
    final received = current.downloaded.toInt();

    return Tooltip(
      message: "downloading ${current.media.description}",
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
