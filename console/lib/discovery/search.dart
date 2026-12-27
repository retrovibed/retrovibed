import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/lucene.dart' as lucene;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/downloads.dart' as downloads;
import 'package:retrovibed/downloads/downloading.scope.dart';
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/library/search.dropdown.dart';
import 'grid.dart';
import 'search.button.dart';

class Search extends StatefulWidget {
  final EdgeInsets padding;
  final TextEditingController? controller;
  final FocusNode? focus;
  final ValueNotifier<media.MediaSearchState> search;
  final ValueNotifier<media.SearchMode> mode;
  final void Function(media.SearchMode) onModeChanged;

  const Search({
    super.key,
    this.padding = EdgeInsets.zero,
    this.controller,
    this.focus,
    required this.search,
    required this.mode,
    required this.onModeChanged,
  });

  @override
  State<Search> createState() => _SearchState();
}

class _SearchState extends State<Search> {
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
              input: ds.SearchTray.kInput.copyWith(hintText: "discover content across the network"),
              controller: widget.controller,
              // the category picks the genre list (music and news for audio, tv/movies for video), a category
              // without genres has no genre filter at all.
              filters: [
                if (lucene.genresFor(mimex.category(state.next.mimetypes)).isNotEmpty)
                  lucene.Genre.auto(
                    'genre',
                    (v) {
                      if (v.isNotEmpty && !state.next.genres.contains(v)) state.next.genres.add(v);
                    },
                    remove: state.next.genres.remove,
                    options: lucene.genresFor(mimex.category(state.next.mimetypes)),
                  ),
              ],
              trailing: [
                SearchButton(search: state, label: ds.Empty),
              ],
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
              help: ds.Hint(const Text("discover content over the network, use @ to access advanced filtering")),
            ),
          ),
          meta.TransfersRow(margin: defaults.margin.copyWith(top: 0, bottom: 0) * 2),
          Expanded(
            child: Grid(
              search: widget.search,
              leading: [
                downloads.DownloadQueue(context.downloading.list),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
