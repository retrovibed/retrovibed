import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/timex.dart' as timex;
import 'package:retrovibed/design.kit/inputs.dart' as inputs;
import 'api.dart' as communityapi;
import 'api.scope.dart';

List<timex.Range> _defaultSegments() {
  final now = DateTime.now();
  return [
    timex.Range(DateTime(now.year, now.month - 1, now.day), now),
    timex.Range(DateTime(now.year, now.month - 3, now.day), now),
    timex.Range(DateTime(now.year - 1, now.month, now.day), now),
    timex.Range(DateTime(now.year - 3, now.month, now.day), now),
  ];
}

class MetricsDashboard extends StatefulWidget {
  final communityapi.Community community;
  final List<timex.Range> segments;

  MetricsDashboard({
    super.key,
    required this.community,
    List<timex.Range>? segments,
  }) : segments = segments ?? _defaultSegments();

  @override
  State<MetricsDashboard> createState() => _MetricsDashboardState();
}

class _MetricsDashboardState extends State<MetricsDashboard> with ds.Stateful, ds.LoadingState {
  communityapi.CommunityMetricsResponse _metrics = communityapi.CommunityMetricsResponse();
  timex.Range _selected = _defaultSegments().first;

  @override
  void initState() {
    super.initState();
    _selected = widget.segments.first;
    ds.postframe(() => _syncAndLoad());
  }

  Future<void> _syncAndLoad() {
    setState(() {
      loading = true;
      cause = ds.Cause.zero;
    });

    final auth = [context.authz.meta.request];

    return httpx
        .withRetry(() => context.apicommunity.metrics.sync(widget.community.id, options: auth))
        .then((_) => _loadMetrics())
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

  Future<void> _loadMetrics() {
    final auth = [context.authz.meta.request];

    return httpx
        .withRetry(
          () => context.apicommunity.metrics.search(
            widget.community.id,
            startDate: _selected.begin,
            endDate: _selected.end,
            options: auth,
          ),
        )
        .then((response) {
          setState(() {
            _metrics = response;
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

  void _changeRange(timex.Range range) {
    setState(() {
      _selected = range;
    });
    _loadMetrics();
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);

    final emptyState = Center(
      child: Column(
        spacing: defaults.spacing,
        children: [
          Icon(
            Icons.analytics_outlined,
            size: 48,
            color: theme.colorScheme.outline,
          ),
          Text(
            'No metrics data yet',
            style: theme.textTheme.bodyMedium?.copyWith(
              color: theme.colorScheme.outline,
            ),
          ),
        ],
      ),
    );

    final content = _metrics.hasSummary()
        ? Row(
            children: [
              Expanded(
                child: _MetricCard(
                  title: 'Subscribers',
                  value: _metrics.summary.subscribers.toString(),
                  icon: Icons.people,
                ),
              ),
              Expanded(
                child: _MetricCard(
                  title: 'Archivers',
                  value: _metrics.totalArchivers.toString(),
                  icon: Icons.archive,
                ),
              ),
            ],
          )
        : emptyState;

    return ds.loading.Guard(
      loading: loading,
      cause: cause,
      ds.Container(
        padding: defaults.padding,
        margin: const EdgeInsets.symmetric(vertical: ds.Defaults.kMarginDouble),
        decoration: BoxDecoration(border: ds.Defaults.kBorder, color: theme.colorScheme.surface),
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Wrap(
              alignment: WrapAlignment.spaceBetween,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                Text('Metrics', style: theme.textTheme.titleMedium),
                ds.LoadingIconButton(
                  icon: Icon(Icons.refresh),
                  onPressed: _syncAndLoad,
                  tooltip: 'Sync metrics',
                ),
              ],
            ),
            inputs.TimeRange(
              segments: widget.segments,
              selected: _selected,
              onChanged: _changeRange,
            ),
            content,
          ],
        ),
      ),
    );
  }
}

class _MetricCard extends StatelessWidget {
  final String title;
  final String value;
  final IconData icon;

  const _MetricCard({
    required this.title,
    required this.value,
    required this.icon,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);

    return Column(
      children: [
        Icon(icon),
        SizedBox(height: defaults.spacing / 2),
        Text(
          value,
          style: theme.textTheme.headlineMedium?.copyWith(
            fontWeight: FontWeight.bold,
          ),
          overflow: TextOverflow.ellipsis,
        ),
        Text(
          title,
          style: theme.textTheme.bodySmall?.copyWith(
            color: theme.colorScheme.outline,
          ),
          overflow: TextOverflow.ellipsis,
        ),
      ],
    );
  }
}
