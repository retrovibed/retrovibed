import 'dart:async';
import 'dart:collection';

import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/lucene.dart' as lucene;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/ddisc.dart' as ddisc;
import 'discovery.card.dart';
import 'empty.results.dart';
import 'search.button.dart';

class Grid extends StatefulWidget {
  final ValueNotifier<media.MediaSearchState> search;
  final List<Widget> leading;

  const Grid({super.key, required this.search, this.leading = const []});

  @override
  State<Grid> createState() => _GridState();
}

class _GridState extends State<Grid> with ds.Stateful, ds.LoadingState {
  List<ddisc.Discovery> _items = [];
  media.MediaSearchRequest? _lastFetchedNext;
  StreamSubscription<ddisc.Discovery>? _subscription;
  final SplayTreeSet<ddisc.Discovery> _found = SplayTreeSet<ddisc.Discovery>(ddisc.compare);

  @override
  void initState() {
    super.initState();
    loading = false;
  }

  Future<void> refresh({bool triggered = true}) {
    _subscription?.cancel();
    _found.clear();

    final req = widget.search.value.next;
    final category = mimex.category(req.mimetypes);

    if (category.isEmpty) {
      setState(() {
        _items = [];
      });
      widget.search.value = media.MediaSearchState(next: req, count: 0);
      return Future.value();
    }

    setState(() {
      _items = [];
      cause = ds.Cause.zero;
      loading = widget.search.value.next.query.isNotEmpty;
    });

    return httpx
        .withRetry(
          () => context.apiddisc.locate(
            media.Locate(
              query: req.query,
              mimetype: category,
              adult: req.adult,
              // genres picked under another category no longer apply.
              genres: req.genres.where(lucene.genresFor(category).containsValue),
            ),
            options: [context.authz.meta.request],
          ),
        )
        .then((stream) {
          final done = Completer<void>();
          _subscription = stream.listen(
            (item) {
              _found.add(item);
              setState(() {
                _items = _found.toList();
                loading = false;
              });
              widget.search.value = media.MediaSearchState(next: req, count: _found.length);
            },
            cancelOnError: true,
            onError: done.completeError,
            onDone: done.complete,
          );
          return done.future;
        })
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero);
          });
        })
        .whenComplete(() {
          setState(() {
            loading = false;
          });
        });
  }

  @override
  void dispose() {
    _subscription?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return ValueListenableBuilder<media.MediaSearchState>(
      valueListenable: widget.search,
      builder: (context, state, _) {
        if (!identical(state.next, _lastFetchedNext)) {
          _lastFetchedNext = state.next;
          ds.postframe(() => refresh());
        }

        return ds.Grid<ddisc.Discovery>(
          cause: cause,
          key: ValueKey('discovery.grid'),
          (context, v) => DiscoveredCard(v, key: ValueKey(v.id)),
          children: _items,
          loading: loading,
          physics: AlwaysScrollableScrollPhysics(),
          leading: widget.leading,
          empty: EmptyResults(SearchButton(search: state)),
        );
      },
    );
  }
}
