import 'package:material_ui/material_ui.dart' hide Row;
import 'package:material_ui/material_ui.dart' as material show Row;
import 'package:retrovibed/design.kit/bytesx.dart';
import 'package:retrovibed/design.kit/errors.dart' as errors;
import 'package:retrovibed/design.kit/help.dart';
import 'package:retrovibed/design.kit/tables.dart' as tables;
import 'package:retrovibed/design.kit/theme.defaults.dart';

// a single in flight transfer: name, progress bar, optional peers, rate, percentage and trailing controls.
class Row extends StatelessWidget {
  static const double kTrailingWidth = 96.0;
  final String name;

  /// progress between 0.0 and 1.0, null when it is unknown: the bar is indeterminate and the rate and
  /// percentage are blank but keep their columns so rows align.
  final double? percentage;

  /// current transfer rate in bytes per second.
  final int rate;

  /// peer count, null hides the peer count but keeps the column so rows align.
  final int? peers;
  final List<Widget> trailing;
  final Widget help;

  /// error widget overlaid on the row when set.
  final Widget cause;

  const Row({
    super.key,
    required this.name,
    this.percentage = 0.0,
    this.rate = 0,
    this.peers,
    this.trailing = const [],
    this.cause = errors.Cause.zero,
    this.help = HelpScope.None,
  });

  @override
  Widget build(BuildContext context) {
    final defaults = Defaults.of(context);
    final progress = percentage;
    final rated = progress == null ? "" : "${bytesx(rate).toIEC600272Format()}/s".padLeft(10);
    final completed = progress == null ? "" : "${(progress * 100).toStringAsFixed(2)}%";
    final peered = peers == null ? "" : peers.toString().padLeft(3);

    return Help(
      Builder(
        builder: (context) {
          final compact = defaults.isCompact;
          if (compact) {
            return tables.TableRow.single(
              cause: cause,
              Column(
                children: [
                  material.Row(
                    spacing: defaults.spacing,
                    children: [
                      Expanded(
                        child: Text(
                          name,
                          overflow: TextOverflow.ellipsis,
                          maxLines: 1,
                        ),
                      ),
                      Expanded(
                        child: _Progress(percentage),
                      ),
                    ],
                  ),
                  material.Row(
                    children: [
                      Expanded(child: peers == null ? const SizedBox() : Icon(Icons.people_outline, size: 16)),
                      Expanded(
                        child: Text(
                          peered,
                          style: const TextStyle(fontFamily: 'monospace'),
                        ),
                      ),
                      Expanded(
                        child: Text(
                          completed.padLeft(7),
                          style: const TextStyle(fontFamily: 'monospace'),
                        ),
                      ),
                      ...trailing,
                    ],
                  ),
                ],
              ),
            );
          }

          return tables.TableRow(
            cause: cause,
            [
              Expanded(
                child: Text(
                  name,
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              Expanded(
                child: _Progress(percentage),
              ),
              SizedBox(width: 16, child: peers == null ? null : Icon(Icons.people_outline, size: 16)),
              SizedBox(
                width: 24,
                child: Text(
                  peered,
                  maxLines: 1,
                  softWrap: false,
                  textAlign: TextAlign.right,
                  style: const TextStyle(fontFamily: 'monospace'),
                ),
              ),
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
                  completed,
                  maxLines: 1,
                  softWrap: false,
                  textAlign: TextAlign.right,
                  style: const TextStyle(fontFamily: 'monospace', fontFeatures: [FontFeature.tabularFigures()]),
                ),
              ),
              // fixed slot sized for two icon buttons so rows with differing controls (e.g. the
              // debug only tune button) keep their columns aligned; the controls sit at the end of the row.
              SizedBox(
                width: kTrailingWidth,
                child: Align(
                  alignment: Alignment.centerRight,
                  child: material.Row(mainAxisSize: MainAxisSize.min, children: trailing),
                ),
              ),
            ],
          );
        },
      ),
      help,
    );
  }
}

// the progress bar, animated at a calmer pace than the material default when the progress is unknown.
class _Progress extends StatefulWidget {
  static const Duration kDuration = Duration(milliseconds: 6000);
  final double? value;
  const _Progress(this.value);

  @override
  State<_Progress> createState() => _ProgressState();
}

class _ProgressState extends State<_Progress> with SingleTickerProviderStateMixin {
  late final AnimationController _controller = AnimationController(vsync: this, duration: _Progress.kDuration);

  @override
  void initState() {
    super.initState();
    _animate();
  }

  @override
  void didUpdateWidget(_Progress old) {
    super.didUpdateWidget(old);
    _animate();
  }

  void _animate() {
    if (widget.value != null) return _controller.stop();
    if (!_controller.isAnimating) _controller.repeat();
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return LinearProgressIndicator(
      value: widget.value,
      controller: widget.value == null ? _controller : null,
      semanticsLabel: 'Linear progress indicator',
    );
  }
}
