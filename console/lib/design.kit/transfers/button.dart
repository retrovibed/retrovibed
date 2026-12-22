import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/buttons.loading.icon.dart';
import 'package:retrovibed/design.kit/help.scope.dart' show HelpScope;
import 'package:retrovibed/design.kit/stateful.dart';
import 'package:retrovibed/downloads/downloading.scope.dart';
import 'package:retrovibed/media/api.dart' as api;
import './icon.dart' as transfer;

// button that starts a transfer and then follows it. while onPressed is pending it behaves like a LoadingIconButton,
// once it resolves with a stream of updates the button is replaced by a progress icon driven by that stream.
// errors from onPressed surface the same way LoadingIconButton surfaces them, an error on the
// stream returns the button to its idle state so the user can retry.
class Button extends StatefulWidget {
  // starts the transfer, resolving with the download that was created. the button registers it with
  // context.downloading.initiated and follows it with context.downloading.watch.
  final Future<api.Download> Function() onPressed;
  // progress of the transfer in the range [0, 1] for a given update.
  final double Function(api.Download) percentage;
  final String tooltip;
  final Widget help;
  final Widget icon;
  final double iconSize;
  final bool disabled;

  const Button({
    super.key,
    required this.onPressed,
    required this.percentage,
    this.tooltip = '',
    this.help = HelpScope.None,
    this.icon = const Icon(Icons.download),
    this.iconSize = 24.0,
    this.disabled = false,
  });

  @override
  State<Button> createState() => _ButtonState();
}

class _ButtonState extends State<Button> with Stateful<Button>, LoadingState<Button> {
  Stream<api.Download> _updates = const Stream<api.Download>.empty();

  Future<void> _press() async {
    // captured up front, the context isn't usable once the widget is disposed while onPressed is pending.
    final Downloading downloading = context.downloading;
    final api.Download started = await widget.onPressed();
    downloading.initiated.add(started);

    final StreamIterator<api.Download> updates = StreamIterator(
      await downloading.watch(started.media.id, started.media.mimetype),
    );
    // disposed while waiting, or the stream ended before any update.
    if (!mounted || !await updates.moveNext()) {
      await updates.cancel();
      return;
    }

    setState(() => _updates = _follow(updates));
  }

  // replays the update already read, then the rest. cancelling this stream (the StreamBuilder does on dispose
  // or when _updates is replaced) cancels the underlying subscription.
  Stream<api.Download> _follow(StreamIterator<api.Download> updates) async* {
    try {
      do {
        yield updates.current;
      } while (await updates.moveNext());
    } finally {
      await updates.cancel();
    }
  }

  @override
  Widget build(BuildContext context) {
    return StreamBuilder<api.Download>(
      stream: _updates,
      initialData: api.download.empty(),
      builder: (context, snapshot) {
        final bool following = !snapshot.hasError && !api.download.isEmpty(snapshot.requireData);
        final double percentage = following ? widget.percentage(snapshot.requireData).clamp(0.0, 1.0) : 0.0;

        return LoadingIconButton(
          onPressed: _press,
          icon: following
              ? transfer.Icon(percentage: percentage, icon: percentage >= 1.0 ? const Icon(Icons.check) : widget.icon)
              : widget.icon,
          tooltip: widget.tooltip,
          help: widget.help,
          iconSize: widget.iconSize,
          disabled: widget.disabled || following,
        );
      },
    );
  }
}
