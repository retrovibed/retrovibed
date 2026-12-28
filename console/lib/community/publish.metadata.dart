import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/timex.dart' as timex;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/library/api.dart' as library_api;
import 'package:retrovibed/library/known.media.form.dart';
import 'package:retrovibed/media/api.scope.dart' as media_api;
import 'package:retrovibed/media/media.known.pb.dart';
import 'content.typography.dart';
import 'publish.item.dart';

// describes each item being published, then records the descriptions.
class PublishMetadata extends StatefulWidget {
  final List<PublishItem> items;
  final void Function(PublishItem) onRemove;
  final VoidCallback onConfirm;
  // true while the metadata is being saved.
  final void Function(bool) onBusy;
  final Future<KnownLookupResponse> Function(String, {List<httpx.Option> options}) knownGet;
  final Future<KnownCreateResponse> Function(KnownCreateRequest, {List<httpx.Option> options}) knownCreate;

  const PublishMetadata({
    super.key,
    required this.items,
    required this.onRemove,
    required this.onConfirm,
    this.onBusy = ds.fnNoop,
    this.knownGet = library_api.known.get,
    this.knownCreate = library_api.known.create,
  });

  @override
  State<PublishMetadata> createState() => _PublishMetadataState();
}

class _PublishMetadataState extends State<PublishMetadata> with ds.Stateful, ds.LoadingState {
  static bool _identified(String id) => id.isNotEmpty && !uuidx.isMinMax(uuidx.fromString(id));

  @override
  void initState() {
    super.initState();
    loading = false;
    for (final item in widget.items) {
      item.invalid = false;
      if (item.loaded) continue;
      // lookups are abandoned when leaving this step, start them again.
      item.requested = false;
      item.cause = ds.Cause.zero;
    }
    ds.postframe(_load);
  }

  @override
  void didUpdateWidget(PublishMetadata old) {
    super.didUpdateWidget(old);
    // an upload can complete after leaving the previous step.
    ds.postframe(_load);
  }

  void _load() {
    if (!mounted) return;
    for (final item in widget.items.where((i) => !i.loaded && !i.requested)) {
      item.requested = true;
      _lookup(item);
    }
  }

  void _defaults(PublishItem item) {
    setState(() {
      item.known = Known(
        description: item.media.description,
        released: timex.formatISO8601(timex.iso8601(item.media.createdAt, empty: timex.now())),
        adult: false,
      );
      item.loaded = true;
    });
  }

  void _lookup(PublishItem item) {
    if (!_identified(item.media.knownMediaId)) return _defaults(item);

    final options = [httpx.Accept.json, context.authz.meta.request];
    httpx
        .withRetry(() => widget.knownGet(item.media.knownMediaId, options: options))
        .then((response) {
          setState(() {
            item.known = response.known;
            item.existing = true;
            item.loaded = true;
          });
        })
        .catchError((_) => _defaults(item), test: httpx.ErrorsTest.err404)
        .catchError((cause) {
          // saving replaces what is recorded, so never fall back to the defaults when the lookup itself failed.
          setState(() {
            item.cause = ds.errors.http.auto(
              cause,
              onTap: () {
                setState(() => item.cause = ds.Cause.zero);
                _lookup(item);
              },
            );
          });
        });
  }

  Future<void> _submit() async {
    final items = widget.items.toList();
    setState(() {
      for (final item in items) {
        item.invalid = item.known.description.trim().isEmpty;
      }
    });
    if (items.any((i) => i.invalid)) return;

    final options = [context.authz.meta.request];
    final apimedia = context.apimedia;

    setState(() => loading = true);
    widget.onBusy(true);

    for (final item in items.where((i) => !i.saved)) {
      if (!mounted) return;
      setState(() => item.cause = ds.Cause.zero);
      try {
        await _save(item, apimedia, options);
      } catch (cause, trace) {
        setState(() {
          item.cause = ds.errors.http.auto(
            cause,
            trace: trace,
            onTap: () => setState(() => item.cause = ds.Cause.zero),
          );
        });
      }
    }

    if (!mounted) return;
    setState(() => loading = false);
    widget.onBusy(false);
    if (widget.items.every((i) => i.saved)) widget.onConfirm();
  }

  Future<void> _save(PublishItem item, media_api.EndpointsMedia apimedia, List<httpx.Option> options) async {
    if (!item.existing || item.edited) {
      final created = await httpx.withRetry(
        () => widget.knownCreate(
          // identified by its content, the library id is the md5 of the bytes.
          KnownCreateRequest(known: item.known.deepCopy()..id = item.media.id),
          options: [httpx.Accept.json, httpx.Content.json, ...options],
        ),
      );
      library_api.known.cache.remove(created.known.uid);
      item.known = created.known;
      item.existing = true;
      item.edited = false;
    }

    final updated = item.media.deepCopy()..knownMediaId = item.known.uid;
    if (_identified(updated.torrentId)) {
      await httpx.withRetry(
        () => apimedia.discovered.metadatasync(updated.torrentId, updated, options: options),
      );
    }

    // without the link publishing the media again would start over from its filename.
    if (updated.knownMediaId != item.media.knownMediaId) {
      await httpx.withRetry(() => apimedia.media.metadatasync(updated.id, updated, options: options));
    }

    item.media = updated;
    item.saved = true;
  }

  Widget _row(BuildContext context, PublishItem item) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);

    return ds.TableRow.single(
      // rebuilt when it becomes invalid so that it expands.
      key: ValueKey((item.media.id, item.invalid)),
      cause: item.cause,
      autoexpand: item.invalid,
      ContentTypography(
        item.title,
        mimetype: item.media.mimetype,
        subtitle: [
          if (item.invalid)
            Text(
              'a title is required',
              style: theme.textTheme.bodySmall?.copyWith(color: theme.colorScheme.error),
            )
          else if (item.title != item.media.description)
            Text(item.media.description, style: theme.textTheme.bodySmall),
        ],
        trailing: [
          if (!item.loaded && item.cause == ds.Cause.zero) ds.loading.Sized(width: 24, height: 24),
          IconButton(
            tooltip: 'remove',
            icon: const Icon(Icons.remove),
            onPressed: loading ? null : () => widget.onRemove(item),
          ),
        ],
      ),
      expanded: !item.loaded
          ? ds.Empty
          : Padding(
              padding: defaults.padding / 2,
              child: AbsorbPointer(
                absorbing: loading,
                child: KnownMediaForm(
                  initial: KnownCreateRequest(known: item.known),
                  onChange: (req) => setState(() {
                    item.known = req.known;
                    item.edited = true;
                    item.saved = false;
                  }),
                ),
              ),
            ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final ready = !loading && widget.items.every((i) => i.loaded);
    final action = Padding(
      padding: defaults.padding / 2,
      child: ElevatedButton.icon(
        onPressed: ready ? _submit : null,
        icon: loading ? ds.loading.Sized(width: 20, height: 20) : const Icon(Icons.check),
        label: const Text('Continue'),
      ),
    );

    return ds.Table<PublishItem>(
      ds.Table.expanded<PublishItem>((item) => _row(context, item)),
      children: widget.items,
      // compact layouts are flipped, the leading widget is the one at the bottom.
      leading: defaults.isCompact ? action : const SizedBox(),
      trailing: defaults.isCompact ? const SizedBox() : action,
    );
  }
}
