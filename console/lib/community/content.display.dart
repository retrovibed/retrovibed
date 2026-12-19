import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/downloads/downloading.scope.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'api.dart' as api;
import 'api.scope.dart';
import 'content.detail.dart';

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
        (item) => _ContentRow(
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

class _ContentRow extends StatelessWidget {
  final api.Community community;
  final api.PublishedContent item;
  final Future<void> Function(api.PublishedContent)? onDelete;

  const _ContentRow({required this.community, required this.item, this.onDelete});

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);

    return ds.TableRow(
      key: ValueKey(item.id),
      [
        Icon(mimex.icon(item.mimetype), size: 40, color: theme.colorScheme.primary),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                item.title.isNotEmpty ? item.title : item.id,
                style: theme.textTheme.bodyLarge,
                overflow: TextOverflow.ellipsis,
              ),
              Wrap(
                spacing: defaults.spacing,
                children: [
                  ds.Bytes(item.bytes),
                  ds.Timestamp.iso8601(item.publishedAt, leading: Text('published ')),
                ],
              ),
            ],
          ),
        ),
        if (item.archivedId != uuidx.min()) Icon(Icons.archive, color: theme.colorScheme.primary),
        ds.LoadingIconButton(
          icon: const Icon(Icons.download),
          tooltip: 'download content',
          onPressed: () => context.apimedia.discovered
              .magnet(
                media.MagnetCreateRequest(uri: item.magnetUri),
                options: [context.authz.meta.request],
              )
              .then((r) {
                context.downloading.current.value = r.download;
                context.downloading.autopeer(r.download.media.id, options: [context.authz.meta.request]);
              })
              .catchError((e, s) {
                throw ds.errors.http.auto(e, trace: s);
              }, test: httpx.ErrorsTest.httpauto),
        ),
        if (onDelete != null)
          ds.LoadingIconButton(
            icon: Icon(Icons.delete, color: defaults.danger),
            tooltip: 'remove content',
            onPressed: () => ds.modals.asyncfn(
              context,
              ds.Confirmation.dangerous(
                content: Text(
                  'Are you sure you want to delist "${item.title.isNotEmpty ? item.title : item.id}"?',
                ),
                onConfirm: (_) => onDelete!(item),
              ),
            ),
          ),
      ],
      expanded: SizedBox(
        width: double.infinity,
        child: ds.Container(
          padding: defaults.padding,
          PublishedContentDetail(item: item),
        ),
      ),
    );
  }
}
