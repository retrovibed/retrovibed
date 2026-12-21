import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/media/api.dart' as api;

class DownloadRowDisplay extends StatelessWidget {
  final api.Download current;
  final List<Widget> trailing;
  final Widget help;

  /// error widget overlaid on the row when set.
  final Widget cause;

  /// current transfer rate in bytes per second.
  final int rate;
  const DownloadRowDisplay({
    super.key,
    required this.current,
    this.cause = ds.Cause.zero,
    this.rate = 0,
    this.trailing = const [],
    this.help = ds.HelpScope.None,
  });

  @override
  Widget build(BuildContext context) {
    return ds.transfers.Row(
      name: current.media.description,
      percentage: ds.transfers.percentage(current.downloaded.toDouble(), current.bytes.toDouble()),
      rate: rate,
      peers: current.peers,
      trailing: trailing,
      help: help,
      cause: cause,
    );
  }
}
