import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/design.kit/forms.dart' as forms;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/billing.dart' as billing;
import 'package:retrovibed/meta/meta.search.pb.dart' as meta;
import 'package:retrovibed/meta/uploads.scope.dart';
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/timex.dart' as timex;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'api.dart';
import 'api.scope.dart';
import 'community.detail.dart';
import 'content.typography.dart';
import 'publish.item.dart';
import 'publish.mode.dart';
import 'publish.mode.edit.dart';

// publishes the items and follows them until the daemon has uploaded them.
class PublishConfirmation extends StatelessWidget {
  final List<PublishItem> items;
  final Community community;
  final VoidCallback onPublished;
  // called when publishing begins, from then on the items cannot be changed.
  final VoidCallback onStarted;
  // how often the uploads are checked.
  final Duration interval;

  const PublishConfirmation({
    super.key,
    required this.items,
    required this.community,
    required this.onPublished,
    this.onStarted = _noop,
    this.interval = const Duration(seconds: 5),
  });

  static void _noop() {}

  @override
  Widget build(BuildContext context) {
    // the daemon cannot be told to stop, so these are kept out of the uploads the user is able to cancel.
    return UploadScope(_Confirmation(this));
  }
}

class _Confirmation extends StatefulWidget {
  final PublishConfirmation config;
  const _Confirmation(this.config);

  @override
  State<_Confirmation> createState() => _ConfirmationState();
}

class _ConfirmationState extends State<_Confirmation> with ds.Stateful, ds.LoadingState {
  String _oauthGoogleId = '';
  bool _polling = false;

  List<PublishItem> get _items => widget.config.items;
  Community get _community => widget.config.community;

  static bool _video(PublishItem item) => mimex.isVideo(item.media.mimetype);

  Iterable<PublishItem> _having(PublishStatus status) => _items.where((i) => i.status == status);

  @override
  void initState() {
    super.initState();
    loading = false;
    if (_items.any(_video)) ds.postframe(_youtube);
  }

  void _youtube() {
    httpx
        .withRetry(() => context.apicommunity.youtube.status(options: [context.authz.meta.request]))
        .then((status) {
          setState(() {
            _oauthGoogleId = status.id;
          });
        })
        .catchError((e) {
          setState(() {
            cause = ds.errors.http.auto(e, onTap: () => setState(() => cause = ds.Cause.zero));
          });
        });
  }

  void _fail(PublishItem item, Object cause, {StackTrace? trace}) {
    setState(() {
      item.status = PublishStatus.failed;
      item.cause = ds.errors.http.auto(
        cause,
        trace: trace,
        onTap: () => setState(() => item.cause = ds.Cause.zero),
      );
    });
  }

  void _progress(PublishItem item, int uploaded, int total) {
    context.uploading.progress.add((item.published.id, item.title, item.media.mimetype, uploaded, total, () {}));
  }

  void _complete(PublishItem item) {
    final bytes = item.published.bytes.toInt();
    setState(() => item.status = PublishStatus.completed);
    _progress(item, bytes, bytes);
  }

  Future<void> _publish(String planId) async {
    final options = [context.authz.meta.request];
    final publish = context.apicommunity.publishing.publish;
    final remaining = _items
        .where((i) => i.status == PublishStatus.pending || i.status == PublishStatus.failed)
        .toList();

    setState(() => loading = true);
    widget.config.onStarted();

    // one at a time: a later item can supersede an earlier one, so the order matters.
    for (final item in remaining) {
      setState(() {
        item.published = PublishedContent();
        item.cause = ds.Cause.zero;
        item.status = PublishStatus.uploading;
      });

      final req = PublishContentRequest(
        publishMode: effectivePublishMode(item.publishMode, planId),
        publishedContent: PublishedContent(
          communityId: _community.id,
          knownMediaId: item.known.uid,
          libraryId: item.media.id,
          oauthGoogleId: item.oauthGoogleId,
        ),
      );

      try {
        final resp = await httpx.withRetry(() => publish(_community.id, req, options: options));
        // closed, what has been accepted continues in the background and the rest is not sent.
        if (!mounted) return;
        item.published = resp.publishedContent;
        // content that was already uploaded keeps the time it was first published, there is nothing to follow.
        if (timex.iso8601(item.published.publishedAt, empty: timex.inf).isBefore(timex.inf)) {
          _complete(item);
          continue;
        }
        _progress(item, 0, httpx.unknownFileSize);
      } catch (cause, trace) {
        if (!mounted) return;
        _fail(item, cause, trace: trace);
      }
    }

    setState(() => loading = false);
  }

  // ids of the community's content that has yet to be uploaded, limited to what has failed when given a range.
  Future<Set<String>> _unpublished({meta.DateRange? failed}) async {
    const limit = 100;
    final options = [context.authz.meta.request];
    final search = context.apicommunity.publishing.search;
    final never = timex.formatISO8601(timex.inf);
    final ids = <String>{};

    // unpublished content is ordered by id, which unlike an offset isn't shifted by uploads completing between pages.
    for (var sync = uuidx.min(); true;) {
      final resp = await search(
        _community.id,
        options: options,
        req: PublishedContentSearchRequest(
          sync: sync,
          published: meta.DateRange(oldest: never, newest: never),
          failed: failed,
          limit: ds.Int64(limit),
        ),
      );
      final before = ids.length;
      ids.addAll(resp.items.map((i) => i.id));
      if (resp.items.length < limit || ids.length == before) return ids;
      sync = resp.items.last.id;
    }
  }

  // never done, the interval is what stops the polling.
  Future<bool> _poll() async {
    if (_polling || !mounted) return false;
    // only what was accepted before asking, anything accepted since would be missing from the answer.
    final tracked = _having(PublishStatus.uploading).where((i) => i.published.id.isNotEmpty).toList();
    if (tracked.isEmpty) return false;

    _polling = true;
    try {
      final failed = await _unpublished(
        failed: meta.DateRange(
          oldest: timex.formatISO8601(timex.epoch),
          newest: timex.formatISO8601(timex.now().add(const Duration(hours: 1))),
        ),
      );
      if (!mounted) return false;
      final uploading = await _unpublished();
      if (!mounted) return false;

      for (final item in tracked) {
        if (failed.contains(item.published.id)) {
          context.uploading.remove(item.published.id);
          _fail(item, 'the upload was rejected, check the publish mode is included in your plan');
          continue;
        }
        if (!uploading.contains(item.published.id)) _complete(item);
      }
    } catch (cause) {
      debugPrint('unable to check published content, trying again: $cause');
    } finally {
      _polling = false;
    }
    return false;
  }

  Widget _transfer(BuildContext context, PublishItem item, List<httpx.UploadProgress> uploads) {
    final completed = item.status == PublishStatus.completed;
    final inflight = uploads.where((u) => u.$1 == item.published.id && u.$5 != httpx.unknownFileSize);

    return ds.transfers.Row(
      key: ValueKey(item.media.id),
      name: item.title,
      percentage: completed
          ? 1.0
          : inflight.map((u) => ds.transfers.percentage(u.$4.toDouble(), u.$5.toDouble())).firstOrNull,
      trailing: [
        if (completed)
          Padding(
            padding: const EdgeInsets.all(8.0),
            child: Icon(Icons.check, color: ds.Defaults.of(context).success),
          ),
      ],
    );
  }

  Widget _settings(BuildContext context, PublishItem item, String planId) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);
    final duplicated = _items.where((i) => i.media.description == item.media.description).length > 1;

    return ds.TableRow.single(
      key: ValueKey(item.media.id),
      cause: item.cause,
      ContentTypography(
        item.title,
        mimetype: item.media.mimetype,
        subtitle: [
          if (duplicated)
            Text(
              'shares its filename with another item, only the last one published will be kept',
              style: theme.textTheme.bodySmall?.copyWith(color: theme.colorScheme.error),
            ),
        ],
        trailing: [
          if (item.status == PublishStatus.failed) Icon(Icons.error_outline, color: theme.colorScheme.error),
          Text(
            publishModeLabel(effectivePublishMode(item.publishMode, planId)),
            style: theme.textTheme.bodySmall,
          ),
        ],
      ),
      expanded: Padding(
        padding: defaults.padding / 2,
        child: AbsorbPointer(
          absorbing: loading,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              PublishModeEdit(
                publishMode: item.publishMode,
                onChanged: (mode) => setState(() => item.publishMode = mode),
              ),
              if (_video(item))
                forms.Checkbox(
                  const Text('Cross-post to YouTube'),
                  value: item.oauthGoogleId.isNotEmpty,
                  onChanged: _oauthGoogleId.isNotEmpty
                      ? (v) => setState(() => item.oauthGoogleId = (v ?? false) ? _oauthGoogleId : '')
                      : null,
                  description: const Text('Upload this content to your linked YouTube account'),
                ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _action(BuildContext context, String planId) {
    if (loading) {
      return ElevatedButton.icon(
        onPressed: null,
        icon: ds.loading.Sized(width: 20, height: 20),
        label: const Text('Publishing'),
      );
    }

    final pending = _having(PublishStatus.pending).length;
    if (pending > 0) {
      return ElevatedButton(
        onPressed: () => _publish(planId),
        child: Text('Publish $pending ${pending == 1 ? 'item' : 'items'}'),
      );
    }

    // uploads continue without us, so there is no need to wait for them.
    final done = ElevatedButton(onPressed: widget.config.onPublished, child: const Text('Done'));
    final failed = _having(PublishStatus.failed).length;
    if (failed == 0) return done;

    return Wrap(
      spacing: ds.Defaults.of(context).spacing,
      children: [
        ElevatedButton(onPressed: () => _publish(planId), child: Text('Retry $failed failed')),
        done,
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);
    final (plan, _) = billing.PlanSummary.fromPlan(billing.Registered.of(context).plan);
    final uploads = context.uploading.list;
    final completed = _having(PublishStatus.completed).length;
    final uploading = _having(PublishStatus.uploading).isNotEmpty;
    final started = _items.any((i) => i.status != PublishStatus.pending);

    final header = Padding(
      padding: defaults.padding / 2,
      child: CommunityDetail(community: _community),
    );
    final action = Padding(
      padding: defaults.padding / 2,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        spacing: defaults.spacing / 2,
        children: [
          if (started) Text('$completed of ${_items.length} uploaded', style: theme.textTheme.bodySmall),
          _action(context, plan.id),
        ],
      ),
    );

    return ds.Poll(
      interval: uploading ? widget.config.interval : Duration.zero,
      onTick: _poll,
      ds.Table<PublishItem>(
        ds.Table.expanded<PublishItem>(
          (item) => switch (item.status) {
            PublishStatus.uploading || PublishStatus.completed => _transfer(context, item, uploads),
            _ => _settings(context, item, plan.id),
          },
        ),
        children: _items,
        cause: cause,
        // compact layouts are flipped, the leading widget is the one at the bottom.
        leading: defaults.isCompact ? action : header,
        trailing: defaults.isCompact ? header : action,
      ),
    );
  }
}
