import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/media/media.pb.dart';
import 'package:retrovibed/community/community.pb.dart';
import 'package:retrovibed/community/publish.content.dart';
import 'package:retrovibed/community/publish.metadata.dart';
import 'package:retrovibed/community/publish.confirmation.dart';
import 'package:retrovibed/community/publish.item.dart';

class _StepIndicator extends StatelessWidget {
  final List<(Widget, Widget, Widget Function(_PublishContainerState))> steps;
  final int current;

  const _StepIndicator({required this.steps, required this.current});

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: steps.asMap().entries.map((entry) {
        final index = entry.key;
        final (_, indicator, _) = entry.value;
        final isActive = current == index;
        final isPast = current > index;

        return Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (index > 0)
              Container(
                width: 24,
                height: 2,
                color: isPast ? theme.colorScheme.primary : theme.colorScheme.outline,
              ),
            Container(
              padding: EdgeInsets.symmetric(horizontal: 8, vertical: 4),
              decoration: BoxDecoration(
                color: isActive
                    ? theme.colorScheme.primary
                    : isPast
                    ? theme.colorScheme.primaryContainer
                    : Colors.transparent,
                borderRadius: BorderRadius.circular(12),
                border: Border.all(
                  color: isActive || isPast ? theme.colorScheme.primary : theme.colorScheme.outline,
                ),
              ),
              child: DefaultTextStyle(
                style: theme.textTheme.labelSmall!.copyWith(
                  color: isActive
                      ? theme.colorScheme.onPrimary
                      : isPast
                      ? theme.colorScheme.primary
                      : theme.colorScheme.outline,
                ),
                child: indicator,
              ),
            ),
          ],
        );
      }).toList(),
    );
  }
}

class PublishContainer extends StatefulWidget {
  final VoidCallback onPublished;
  final VoidCallback onCancel;
  final Community? community;

  const PublishContainer({
    super.key,
    required this.onPublished,
    required this.onCancel,
    this.community,
  });

  @override
  State<PublishContainer> createState() => _PublishContainerState();
}

class _PublishContainerState extends State<PublishContainer> with ds.Stateful, ds.LoadingState {
  int _step = 0;
  // the items being published, in the order they were selected.
  List<PublishItem> _items = [];
  // the items are being saved or published, so they and the step cannot be changed.
  bool _locked = false;

  @override
  void initState() {
    super.initState();
    loading = false;
  }

  void navigate(int delta) {
    setState(() {
      _step = (_step + delta).clamp(0, _steps.length - 1);
    });
  }

  PublishItem? _selected(Media media) => _items.where((i) => i.media.id == media.id).firstOrNull;

  PublishItem _create(Media media) =>
      PublishItem(media, publishMode: widget.community?.defaultPublishMode ?? PublishMode.UNLISTED);

  void _toggle(Media media) {
    final upd = _selected(media) == null ? _create(media) : null;
    setState(() {
      _items = ds.fnOnChangeOrInsert(_items, upd, (i) => i.media.id == media.id);
    });
  }

  // uploads can complete after moving on from the first step.
  void _uploaded(Media media) {
    final confirming = _step == _steps.length - 1;
    // already publishing, the upload is available in the library.
    if (confirming && _locked) return;
    // uploading a file that is already selected results in the same media, keep its edits.
    final upd = _selected(media) ?? _create(media);
    setState(() {
      _items = ds.fnOnChangeOrInsert(_items, upd, (i) => i.media.id == media.id);
      // it still has to be described.
      if (confirming) _step = 1;
    });
  }

  void _remove(PublishItem item) {
    setState(() {
      _items = ds.fnOnChange(_items, null, (i) => i.media.id == item.media.id);
      if (_items.isEmpty) _step = 0;
    });
  }

  static final List<(Widget, Widget, Widget Function(_PublishContainerState))> _steps = [
    (
      const Text('Select Content'),
      const Text('Library'),
      (s) => PublishContent(
        items: s._items,
        onToggle: s._toggle,
        onUploaded: s._uploaded,
        onContinue: () => s.navigate(1),
      ),
    ),
    (
      const Text('Media Info'),
      const Text('Media'),
      (s) => PublishMetadata(
        items: s._items,
        onRemove: s._remove,
        onBusy: (busy) => s.setState(() => s._locked = busy),
        onConfirm: () => s.navigate(1),
      ),
    ),
    (
      const Text('Confirm Publishing'),
      const Text('Confirm'),
      (s) => PublishConfirmation(
        items: s._items,
        community: s.widget.community ?? Community(),
        onStarted: () => s.setState(() => s._locked = true),
        onPublished: s.widget.onPublished,
      ),
    ),
  ];

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);
    final (title, _, builder) = _steps[_step];

    return ds.Container(
      padding: defaults.padding / 2,
      decoration: BoxDecoration(color: theme.colorScheme.surface),
      constraints: BoxConstraints(maxWidth: 700, maxHeight: 600),
      Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              if (_step > 0) IconButton(onPressed: _locked ? null : () => navigate(-1), icon: Icon(Icons.arrow_back)),
              DefaultTextStyle(
                style: theme.textTheme.headlineSmall!,
                textAlign: TextAlign.center,
                child: title,
              ),
              IconButton(onPressed: widget.onCancel, icon: Icon(Icons.close)),
            ],
          ),
          _StepIndicator(steps: _steps, current: _step),
          SizedBox(height: defaults.spacing * 2),
          Expanded(child: builder(this)),
        ],
      ),
    );
  }
}
