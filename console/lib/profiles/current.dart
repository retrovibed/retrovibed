import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/design.kit/forms.dart' as forms;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:url_launcher/url_launcher.dart';

class Current extends StatefulWidget {
  @override
  State<StatefulWidget> createState() {
    return _CurrentState();
  }
}

class _CurrentState extends State<Current> with ds.Stateful, ds.LoadingState {
  authn.Session current = authn.sessions.zero();

  void refresh() {
    setState(() {
      loading = true;
      cause = ds.Cause.zero;
    });

    context.session.auto
        .then((session) {
          setState(() {
            loading = false;
            current = session;
          });
        })
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.cause.offline(cause, onTap: refresh);
          });
        }, test: ds.errors.network.offline)
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.cause.connectivity(cause, onTap: refresh);
          });
        }, test: ds.errors.network.connectivity)
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.cause.unknown(cause, onTap: refresh);
          });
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
    refresh();
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    return forms.Container(
      padding: defaults.padding,
      cause: cause,
      loading: loading,
      Column(
        mainAxisSize: MainAxisSize.min,
        spacing: defaults.spacing,
        children: [
          forms.Field(
            label: Text("id"),
            input: Text(current.account.id),
            trailing: [
              if (context.developer.subscription)
                ds.LoadingIconButton(
                  icon: Icon(Icons.public),
                  tooltip: "open web console with this account",
                  onPressed: () async {
                    httpx
                        .withRetry(
                          () => authn.otp(options: [context.authz.cloud.request]),
                        )
                        .then((r) {
                          final Uri q = Uri.https(httpx.consoleendpoint(), "/", {
                            "lt": r.token,
                          });
                          launchUrl(q);
                        })
                        .catchError((cause) {
                          setState(() {
                            this.cause = ds.errors.cause.unknown(cause, onTap: refresh);
                          });
                        });
                  },
                ),
            ],
          ),
          forms.Field(
            label: Text("name"),
            input: Text(current.account.description),
          ),
        ],
      ),
    );
  }
}
