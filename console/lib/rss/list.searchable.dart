import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/design.kit/forms.dart' as forms;
import 'list.dart';
import 'feed.new.dart';
import 'api.dart' as api;
import 'api.scope.dart';

class ListSearchable extends StatefulWidget {
  ListSearchable({super.key});

  @override
  State<ListSearchable> createState() => SearchableView();
}

class SearchableView extends State<ListSearchable> with ds.Stateful, ds.LoadingState {
  Widget _overlay = ds.Empty;
  api.Feed _created = api.Feed();
  api.FeedSearchResponse _res = api.FeedSearchResponse(
    next: api.FeedSearchRequest(
      query: '',
      offset: ds.Int64(0),
      limit: ds.Int64(10),
    ),
    items: [],
  );

  Future<api.FeedSearchResponse> refresh(api.FeedSearchRequest next) {
    return context.apirss
        .search(next, options: [context.authz.meta.request])
        .then((r) {
          setState(() {
            _res = r;
          });
          return r;
        })
        .whenComplete(() {
          setState(() {
            loading = false;
          });
        });
  }

  @override
  void initState() {
    super.initState();
    ds.postframe(() {
      refresh(_res.next).catchError((e) {
        setState(() {
          cause = ds.errors.cause.unknown(e, onTap: () => this.cause = ds.Cause.zero);
        });
        return _res;
      });
    });
  }

  void resetleading() => setState(() {
    _overlay = ds.Empty;
    loading = false;
    _created = api.Feed();
  });

  void updatefeed(api.Feed upd) => setState(() {
    _created = upd;
    _overlay = _FeedCreate(
      current: upd,
      onCancel: resetleading,
      onSubmit: submitfeed,
      onChange: updatefeed,
    );
  });

  void submitfeed(api.Feed n) {
    setState(() => loading = true);
    api
        .create(
          api.FeedCreateRequest(feed: n),
          options: [context.authz.meta.request],
        )
        .then((v) {
          refresh(_res.next);
          return v;
        })
        .then((v) => resetleading())
        .catchError((e) {
          setState(() {
            cause = ds.errors.cause.unknown(e, onTap: () => this.cause = ds.Cause.zero);
            loading = false;
          });
        });
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final feedproto = _FeedCreate(
      current: _created,
      onCancel: resetleading,
      onSubmit: submitfeed,
      onChange: updatefeed,
    );

    return ds.Table(
      loading: loading,
      cause: cause,
      padding: defaults.padding / 2,
      leading: ds.SearchTray(
        autofocus: defaults.desktop,
        input: ds.SearchTray.kInput.copyWith(hintText: "search feeds"),
        onSubmitted: (v) {
          setState(() {
            _res.next.query = v;
            _res.next.offset = ds.Int64(0);
          });
          return refresh(_res.next);
        },
        next: (i) {
          setState(() {
            _res.next.offset = i;
          });
          refresh(_res.next);
        },
        current: _res.next.offset,
        empty: _res.items.length < _res.next.limit.toInt(),
        leading: [
          IconButton(
            onPressed: () {
              setState(() {
                _overlay = _overlay == ds.Empty ? feedproto : ds.Empty;
              });
            },
            icon: Icon(_overlay == ds.Empty ? Icons.add : Icons.remove),
          ),
        ],
      ),
      children: _res.items,
      ds.Table.expanded<api.Feed>(
        (w) => Item(
          key: ValueKey(w.id),
          current: w,
          onChange: (v) {
            final upd = ds.fnOnChange(_res.items, v, (old) => old.id == w.id);
            setState(() {
              _res = api.FeedSearchResponse(
                next: _res.next.deepCopy(),
                items: upd,
              );
            });
          },
        ),
      ),
      empty: feedproto,
      overlay: _overlay,
    );
  }
}

class _FeedCreate extends StatelessWidget {
  final api.Feed current;
  final Function(api.Feed)? onChange;
  final Function(api.Feed)? onSubmit;
  final Function()? onCancel;

  _FeedCreate({
    required this.current,
    this.onChange,
    this.onCancel,
    this.onSubmit,
  });

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    return ds.Card(
      alignment: null,
      padding: EdgeInsets.zero,
      forms.Container(
        Column(
          spacing: defaults.spacing,
          mainAxisSize: MainAxisSize.min,
          children: [
            FeedNew(current: current, onChange: onChange),
            Row(
              spacing: defaults.spacing,
              children: [
                Spacer(),
                ds.LoadingButton(
                  Text("cancel"),
                  onPressed: () async => onCancel?.call(),
                ),
                ds.LoadingButton(
                  Text("create"),
                  onPressed: () async => onSubmit?.call(current),
                ),
                Spacer(),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
