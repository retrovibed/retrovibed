import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/downloads.dart' as downloads;
import 'package:retrovibed/downloads/downloading.scope.dart';
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/meta/meta.search.pb.dart' show DateRange;
import 'package:retrovibed/timex.dart' as timex;
import 'package:retrovibed/lucene.dart' as lucene;
import 'grid.display.dart';
import 'grid.setting.dart';
import 'search.dropdown.dart';
import 'empty.results.dart';

class Search extends StatefulWidget {
  final EdgeInsets padding;
  final TextEditingController? controller;
  final FocusNode? focus;
  final String highlighted;
  final ValueNotifier<media.MediaSearchState> search;
  final ValueNotifier<media.SearchMode> mode;
  final void Function(media.SearchMode) onModeChanged;

  const Search({
    super.key,
    this.padding = EdgeInsets.zero,
    this.controller,
    this.focus,
    required this.highlighted,
    required this.search,
    required this.mode,
    required this.onModeChanged,
  });

  @override
  State<Search> createState() => _SearchState();
}

class _SearchState extends State<Search> with ds.Stateful, ds.LoadingState {
  Widget _tuning = ds.Empty;

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);

    return ds.Container(
      padding: widget.padding,
      Column(
        verticalDirection: defaults.isCompact ? VerticalDirection.up : VerticalDirection.down,
        children: [
          ValueListenableBuilder<media.MediaSearchState>(
            valueListenable: widget.search,
            builder: (context, state, _) => ds.SearchTray(
              autoscroll: true,
              focus: widget.focus,
              autofocus: defaults.desktop,
              input: ds.SearchTray.kInput.copyWith(hintText: "search library, @... for filters"),
              filters: [
                lucene.Boolean.auto('hidden', false, (v) {
                  final freshNext = widget.search.value.next.clone()..hidden = v;
                  widget.search.value = media.MediaSearchState(
                    next: freshNext,
                    count: widget.search.value.count,
                  );
                }),
                lucene.DateRange.auto('created', timex.Range.everything(), (v) {
                  final freshNext = widget.search.value.next.clone()
                    ..created = DateRange(oldest: timex.formatISO8601(v.begin), newest: timex.formatISO8601(v.end));
                  widget.search.value = media.MediaSearchState(
                    next: freshNext,
                    count: widget.search.value.count,
                  );
                }),
                lucene.DateRange.auto('updated', timex.Range.everything(), (v) {
                  final freshNext = widget.search.value.next.clone()
                    ..updated = DateRange(oldest: timex.formatISO8601(v.begin), newest: timex.formatISO8601(v.end));
                  widget.search.value = media.MediaSearchState(
                    next: freshNext,
                    count: widget.search.value.count,
                  );
                }),
              ],
              controller: widget.controller,
              tuning: ds.buttons.Settings(
                onPressed: () => setState(() {
                  _tuning = _tuning == ds.Empty ? GridSettings() : ds.Empty;
                }),
                help: ds.Hint(Text("display advance settings")),
              ),
              onSubmitted: (v) {
                final freshNext = widget.search.value.next.clone()
                  ..query = v.trim()
                  ..offset = ds.Grid.int64(0);
                widget.search.value = media.MediaSearchState(
                  next: freshNext,
                  count: widget.search.value.count,
                );
                widget.focus?.requestFocus();
                ds.textediting.refocus(widget.controller);
                return Future.value();
              },
              next: (i) {
                final freshNext = widget.search.value.next.clone()..offset = i;
                widget.search.value = media.MediaSearchState(
                  next: freshNext,
                  count: widget.search.value.count,
                );
              },
              current: state.next.offset,
              empty: ds.Grid.int64(state.count) < state.next.limit,
              leading: [
                ds.CompactingMenu.pinned(
                  SearchUploadDropdown(
                    search: widget.search,
                    mode: widget.mode,
                    onModeChanged: widget.onModeChanged,
                  ),
                ),
              ],
              help: ds.Hint(const Text("search your library, use @ to access advanced filtering")),
            ),
          ),
          meta.TransfersRow(),
          downloads.DownloadQueue(context.downloading.list),
          Expanded(
            child: Grid(
              search: widget.search,
              highlighted: widget.highlighted,
              empty: EmptyResults(onDiscover: () => widget.onModeChanged(media.SearchMode.discovery)),
              leading: [
                _tuning,
              ],
            ),
          ),
        ],
      ),
    );
  }
}
