import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import 'api.dart' as api;
import 'api.scope.dart';
import 'content.row.dart';

class CommunityContentDisplay extends StatefulWidget {
  final api.Community community;
  final Widget help;

  const CommunityContentDisplay({
    super.key,
    required this.community,
    this.help = ds.HelpScope.None,
  });

  @override
  State<CommunityContentDisplay> createState() => _CommunityContentDisplayState();
}

class _CommunityContentDisplayState extends State<CommunityContentDisplay> with ds.Stateful, ds.LoadingState {
  api.PublishedContentSearchResponse _resp = api.PublishedContentSearchResponse(
    next: api.PublishedContentSearchRequest(
      offset: ds.Int64(0),
      limit: ds.Int64(20),
      query: "",
    ),
  );

  @override
  void initState() {
    super.initState();
    ds.postframe(() => api.isStale(widget.community) ? _resync() : _refresh(_resp.next));
  }

  Future<void> _load(Future<api.PublishedContentSearchResponse> Function() fn) {
    setState(() {
      loading = true;
      cause = ds.Cause.zero;
    });

    return httpx
        .withRetry(fn)
        .then((response) {
          setState(() {
            _resp = response;
          });
        })
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.http.auto(cause, onTap: () => this.cause = ds.Cause.zero);
          });
        }, test: httpx.ErrorsTest.httpauto)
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

  Future<void> _refresh(api.PublishedContentSearchRequest req) => _load(
    () => context.apicommunity.publishing.search(
      widget.community.id,
      req: req,
      options: [context.authz.meta.request],
    ),
  );

  Future<void> _resync() => _load(
    () => context.apicommunity.communities.resync(
      widget.community.id,
      options: [context.authz.meta.request],
    ),
  );

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);
    final session = context.session.current;
    final owned = session.account.id == widget.community.accountId;

    return ds.Table<api.PublishedContent>(
      ds.Table.expanded<api.PublishedContent>(
        (item) => ContentRow(
          community: widget.community,
          item: item,
          onDelete: owned
              ? (content) => httpx
                    .withRetry(
                      () =>
                          context.apicommunity.publishing.tombstone(content.id, options: [context.authz.meta.request]),
                    )
                    .then((_) {
                      setState(() {
                        _resp.items.remove(content);
                      });
                    })
              : null,
        ),
      ),
      loading: loading,
      cause: cause,
      children: _resp.items,
      leading: ds.SearchTray(
        input: ds.SearchTray.kInput.copyWith(hintText: "search content"),
        onSubmitted: (q) {
          setState(
            () => _resp.next
              ..query = q
              ..offset = ds.Int64(0),
          );
          return _refresh(_resp.next);
        },
        next: (i) {
          setState(() => _resp.next..offset = i);
          _refresh(_resp.next);
        },
        current: _resp.next.offset,
        empty: ds.Int64(_resp.items.length) < _resp.next.limit,
        help: widget.help,
      ),
      empty: Center(
        child: Padding(
          padding: EdgeInsets.all(defaults.spacing * 4),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            spacing: defaults.spacing,
            children: [
              Icon(Icons.folder_off, size: 48, color: theme.colorScheme.outline),
              Text(
                'No content published yet',
                style: theme.textTheme.bodyMedium?.copyWith(
                  color: theme.colorScheme.outline,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
