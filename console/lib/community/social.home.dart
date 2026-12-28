import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/library.dart' as lib;
import 'package:retrovibed/media.dart' as media;
import 'api.dart';
import 'api.scope.dart';
import 'community.button.discover.dart';
import 'socials.card.dart';
import 'socials.details.dart';

// Lists the account's communities, each with Photo/Video/Library/Info
// buttons; Info expands the set of publish plugins the community publishes
// through, which is where they are attached and detached.
class SocialHome extends StatefulWidget {
  final EdgeInsets padding;
  final ValueNotifier<media.SearchMode> mode;
  final void Function(media.SearchMode) onModeChanged;
  final ValueNotifier<media.MediaSearchState> search;

  const SocialHome({
    super.key,
    required this.mode,
    required this.onModeChanged,
    required this.search,
    this.padding = EdgeInsets.zero,
  });

  @override
  State<SocialHome> createState() => _SocialHomeState();
}

class _SocialHomeState extends State<SocialHome> with ds.Stateful, ds.LoadingState {
  CommunitySearchResponse _resp = CommunitySearchResponse(
    next: CommunitySearchRequest(
      offset: ds.Int64(0),
      limit: ds.Int64(20),
    ),
  );
  Widget _focused = ds.Empty;
  final ValueNotifier<DiscoverySearch> _search = ValueNotifier(DiscoverySearch(CommunitySearchRequest()));
  final StreamController<Community> _discoveries = StreamController();
  List<Community> _discovered = const [];

  Future<void> _refresh() {
    _search.value = DiscoverySearch(_resp.next.deepCopy());
    setState(() {
      loading = true;
      _discovered = const [];
    });
    return httpx
        .withRetry(() => context.apicommunity.communities.search(_resp.next, options: [context.authz.meta.request]))
        .then((response) {
          setState(() {
            _resp = response;
            cause = ds.Cause.zero;
            loading = false;
          });
        })
        .catchError((cause) {
          setState(() {
            loading = false;
            this.cause = ds.errors.http.auto(cause, onTap: () => this.cause = ds.Cause.zero);
          });
        }, test: httpx.ErrorsTest.httpauto)
        .catchError((cause) {
          setState(() {
            loading = false;
            this.cause = ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero);
          });
        });
  }

  @override
  void dispose() {
    _search.dispose();
    _discoveries.close();
    super.dispose();
  }

  @override
  void initState() {
    super.initState();
    _discoveries.stream.listen(
      (c) => setState(() => _discovered = ds.fnOnChangeOrInsert(_discovered, c, (o) => o.id == c.id)),
    );
    ds.postframe(_refresh);
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final items = _discovered.fold<List<Community>>(
      _resp.items,
      (items, c) => ds.fnOnChangeOrInsert(items, c, (o) => o.id == c.id),
    );

    return ds.Container(
      Column(
        verticalDirection: defaults.isCompact ? VerticalDirection.up : VerticalDirection.down,
        children: [
          ds.SearchTray(
            autoscroll: true,
            autofocus: defaults.desktop,
            input: ds.SearchTray.kInput.copyWith(hintText: "search communities"),
            onSubmitted: (v) {
              setState(() {
                _resp.next
                  ..query = v
                  ..offset = ds.Int64(0);
              });
              return _refresh();
            },
            next: (i) {
              setState(() {
                _resp.next.offset = i;
              });
              _refresh();
            },
            current: _resp.next.offset,
            tuning: ds.CompactingMenu.pinned(DiscoverButton(search: _search, discovered: _discoveries.sink)),
            empty: ds.Int64(items.length) < _resp.next.limit,
            leading: [
              ds.CompactingMenu.pinned(
                lib.DropdownNavMenu.options(
                  icon: const Icon(Icons.share),
                  search: widget.search,
                  mode: widget.mode,
                  onModeChanged: widget.onModeChanged,
                ),
              ),
            ],
            help: ds.Hint(const Text("search for communities to publish to")),
          ),
          Expanded(
            child: ds.Grid<Community>(
              (context, v) => SocialCard(
                community: v,
                focused: ValueKey(v.id) == _focused.key,
                onInfo: () => setState(() {
                  final key = ValueKey(v.id);
                  _focused = key == _focused.key
                      ? ds.Empty
                      : ds.Container(
                          key: key,
                          padding: defaults.padding.copyWith(top: 0, bottom: 0),
                          SocialCommunityDetails(v),
                        );
                }),
              ),
              leading: [_focused],
              physics: const AlwaysScrollableScrollPhysics(),
              children: items,
              loading: loading,
              cause: cause,
              aspectRatio: 3 / 2,
              maxCrossAxisExtent: 420,
              empty: ds.Container(const Center(child: Text('No communities found'))),
            ),
          ),
        ],
      ),
    );
  }
}
