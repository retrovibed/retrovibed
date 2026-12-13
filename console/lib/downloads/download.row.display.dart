import 'dart:math' as math;
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/media/api.dart' as api;

class DownloadRowDisplay extends StatelessWidget {
  final api.Download current;
  final Widget? Function(BuildContext)? trailing;
  final Widget help;

  /// current transfer rate in bytes per second.
  final int rate;
  const DownloadRowDisplay({
    super.key,
    required this.current,
    this.rate = 0,
    this.trailing,
    this.help = ds.HelpScope.None,
  });

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final rated = "${ds.bytesx(rate).toIEC600272Format()}/s".padLeft(10);
    var percentage = math.min(
      current.bytes == 0 ? 0.0 : (current.downloaded.toDouble() / current.bytes.toDouble()),
      1.0,
    );

    return ds.Help(
      ds.ErrorBoundary(
        SelectionArea(
          child: Builder(
            builder: (context) {
              final compact = defaults.isCompact;
              if (compact) {
                return ds.TableRow.single(
                  padding: defaults.padding,
                  Column(
                    children: [
                      Row(
                        spacing: defaults.spacing,
                        children: [
                          Expanded(
                            child: Text(
                              current.media.description,
                              overflow: TextOverflow.ellipsis,
                              maxLines: 1,
                            ),
                          ),
                          Expanded(
                            child: LinearProgressIndicator(
                              value: percentage,
                              semanticsLabel: 'Linear progress indicator',
                            ),
                          ),
                        ],
                      ),
                      Row(
                        spacing: defaults.spacing,
                        children: [
                          Expanded(child: Icon(Icons.people_outline, size: 16)),
                          Expanded(
                            child: Text(
                              current.peers.toString().padLeft(3),
                              style: const TextStyle(fontFamily: 'monospace'),
                            ),
                          ),
                          Expanded(
                            child: Text(
                              "${(percentage * 100).toStringAsFixed(2).padLeft(6)}%",
                              style: const TextStyle(fontFamily: 'monospace'),
                            ),
                          ),
                          trailing?.call(context) ?? const SizedBox(),
                        ],
                      ),
                    ],
                  ),
                );
              }

              return ds.TableRow(padding: defaults.padding, [
                Expanded(
                  child: Text(
                    current.media.description,
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
                Expanded(
                  child: LinearProgressIndicator(
                    value: percentage,
                    semanticsLabel: 'Linear progress indicator',
                  ),
                ),
                Icon(Icons.people_outline, size: 16),
                Text(current.peers.toString().padLeft(3), style: const TextStyle(fontFamily: 'monospace')),
                SizedBox(
                  width: 88,
                  child: Text(
                    rated.trim(),
                    textAlign: TextAlign.right,
                    style: const TextStyle(fontFamily: 'monospace', fontFeatures: [FontFeature.tabularFigures()]),
                  ),
                ),
                SizedBox(
                  width: 80,
                  child: Text(
                    "${(percentage * 100).toStringAsFixed(2)}%",
                    maxLines: 1,
                    softWrap: false,
                    textAlign: TextAlign.right,
                    style: const TextStyle(fontFamily: 'monospace', fontFeatures: [FontFeature.tabularFigures()]),
                  ),
                ),
                trailing?.call(context) ?? const SizedBox(),
              ]);
            },
          ),
        ),
      ),
      help,
    );
  }
}
