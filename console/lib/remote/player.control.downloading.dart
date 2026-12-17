import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/downloads.dart' as downloads;
import 'package:retrovibed/media/api.dart' as api;

// circular icon displayed in the player controls while downloads are active. listens to the
// current download, the one furthest along: hidden while there is none, shown with live progress while there is.
class PlayerControlDownloading extends StatelessWidget {
  static const String help = "progress of the download furthest along on this device";

  final EdgeInsets padding;

  const PlayerControlDownloading({Key? key, this.padding = EdgeInsets.zero}) : super(key: key);

  @override
  Widget build(BuildContext context) {
    return ds.transfers.Icon.watch(
      padding: padding,
      tooltip: help,
      help: ds.Hint(const Text(help)),
      context.downloading.current,
      (current) {
        if (api.download.isEmpty(current)) return null;
        final total = current.bytes.toInt();
        final received = current.downloaded.toInt();
        return total > 0 ? (received / total).clamp(0.0, 1.0) : 0.0;
      },
    );
  }
}
