import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart' show TextInput;
import 'api.dart' as api;
import 'authz.context.dart';
import 'api.scope.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/design.kit/forms.dart' as forms;
import 'package:retrovibed/meta.dart' as metaapi;
import 'package:retrovibed/retrovibed.dart' as retro;
import 'package:retrovibed/design.kit/modals.dart' as modals;

class Login extends StatefulWidget {
  // used to mark that this device has been registered/logged in at least once.
  // to a non-guest account. used to switch between login/registered in the nav menu.
  static const String gatedregistered = "registered";

  final String Function() publicKey;
  final Future<void> Function(String, String) seed;
  final Future<void> Function() authenticated;
  final Future<void> Function() unseed;
  final Future<void> Function() guest;

  /// require the password to be entered twice.
  final bool confirmation;

  Login({
    super.key,
    this.publicKey = retro.public_key,
    this.seed = retro.seed,
    this.unseed = retro.unseed,
    this.guest = retro.guest,
    this.authenticated = _noop,
    this.confirmation = false,
  });

  static Future<void> _noop() => Future.value();

  /// logs out and asks for a new identity. dismissing the modal without one
  /// logs the guest back in so the app is never left without credentials.
  static Future<void> modal(
    BuildContext context, {
    Future<void> Function() unseed = retro.unseed,
    Future<void> Function() guest = retro.guest,
    Future<void> Function() daemon = api.startdaemon,
    String Function() publicKey = retro.public_key,
    bool confirmation = false,
  }) {
    final meta = context.authz.meta;
    final sessions = context.session;

    return unseed()
        .then(
          (_) => ds.modals.asyncfn<void>(
            context,
            (completion) => Login(
              guest: guest,
              publicKey: publicKey,
              confirmation: confirmation,
              // switches the app to the new identity, the guard follows the meta token
              // and a different profile remounts everything below Authenticated.
              authenticated: () => daemon()
                  .then((_) => meta.refresh())
                  .then((_) => meta.token.localOnly ? Future.value(api.sessions.zero()) : _account(sessions))
                  .then(sessions.replace)
                  .then((_) => completion.complete()),
            ),
          ),
        )
        .then((_) {
          if (publicKey().isNotEmpty) return Future<void>.value();
          return _guest(meta, sessions, guest, daemon);
        });
  }

  static Future<void> _guest(
    AuthzView<metaapi.Token> meta,
    SessionView sessions,
    Future<void> Function() guest,
    Future<void> Function() daemon,
  ) {
    return guest().then((_) => daemon()).then((_) => meta.refresh()).then((_) => sessions.replace(api.sessions.zero()));
  }

  static Future<api.Session> _account(SessionView sessions) {
    return sessions.api.login().then<api.Session>((v) {
      switch (v.profiles.length) {
        case 0:
          return sessions.api.signup();
        case 1:
          return sessions.api.current(v.profiles.first.token);
        default:
          return Future.error(
            new Exception("multiple profiles not currently supported"),
          );
      }
    });
  }

  @override
  State<Login> createState() => _LoginState();
}

class _LoginState extends State<Login> with ds.Stateful, ds.LoadingState {
  bool _isObscured = true;
  bool _acceptedTos = false;
  String _username = '';
  String _password = '';
  String _confirm = '';

  @override
  void initState() {
    super.initState();
    loading = false;
  }

  Future<void> _logout() {
    return widget
        .unseed()
        .then((_) {
          setState(() {
            loading = false;
          });
        })
        .catchError((e) {
          setState(() {
            cause = ds.errors.cause.unknown(e, onTap: () => this.cause = ds.Cause.zero);
          });
        });
  }

  // continues once credentials exist, a failure discards them.
  Future<void> _checkKey() {
    if (widget.publicKey().isEmpty) return Future.sync(() {});

    return widget
        .authenticated()
        .then((_) {
          setState(() {
            loading = false;
          });
        })
        .catchError((e) {
          _logout().then((_) {
            setState(() {
              loading = false;
              cause = ds.errors.cause.unknown(e, onTap: () => this.cause = ds.Cause.zero);
            });
          });
        });
  }

  Future<void> _seed() async {
    cause = ds.Cause.zero;

    // prevent resubmissions while running
    if (loading) return;
    setState(() {
      loading = true;
    });

    return widget
        .seed(_username, _password)
        .then((_ignored) {
          TextInput.finishAutofillContext();
          return _ignored;
        })
        .catchError((e) {
          print(e);
          setState(() {
            cause = ds.errors.cause.text("login failed", onTap: () => this.cause = ds.Cause.zero);
          });
        })
        .then((_) => _checkKey())
        .then((_) {
          context.gated.set(Login.gatedregistered, true);
        })
        .whenComplete(() {
          setState(() {
            loading = false;
          });
        });
  }

  Future<void> _guestLogin() async {
    cause = ds.Cause.zero;
    return widget
        .guest()
        .then((_) {
          _checkKey();
        })
        .catchError((e) {
          print(e);
          setState(() {
            cause = ds.errors.cause.text("guest login failed", onTap: () => this.cause = ds.Cause.zero);
          });
        });
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final obscureicon = IconButton(
      icon: Icon(
        _isObscured ? Icons.visibility : Icons.visibility_off,
      ),
      onPressed: () {
        setState(() {
          _isObscured = !_isObscured;
        });
      },
    );

    return ds.Masked(
      alignment: Alignment.center,
      modals.Node(
        ds.HelpGlobal(
          ds.loading.Boundary(
            loading: loading,
            cause: cause,
            origin: '_LoginState',
            ds.Container(
              padding: defaults.padding,
              constraints: BoxConstraints(maxWidth: 375),
              decoration: BoxDecoration(
                border: defaults.border,
                borderRadius: defaults.borderRadius,
                color: Theme.of(context).colorScheme.surfaceContainerLowest,
              ),
              SingleChildScrollView(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  spacing: defaults.spacing,
                  children: [
                    Row(
                      children: [
                        ds.LoadingIconButton.guest(
                          tooltip: "continue as guest",
                          onPressed: _guestLogin,
                        ),
                        Expanded(
                          child: Text(
                            'Retrovibed',
                            style: Theme.of(context).textTheme.headlineSmall,
                            textAlign: TextAlign.center,
                          ),
                        ),
                        ds.LoadingIconButton.close(
                          tooltip: "close",
                          // dismissing completes the modal, which logs the guest back in when there is no identity.
                          onPressed: () async => modals.of(context)?.push(null),
                        ),
                      ],
                    ),
                    Text(
                      'setup your device',
                      style: Theme.of(context).textTheme.bodyMedium,
                    ),
                    AutofillGroup(
                      child: Column(
                        mainAxisSize: MainAxisSize.min,
                        spacing: defaults.spacing,
                        children: [
                          SizedBox.square(dimension: 32),
                          TextFormField(
                            autofocus: true,
                            initialValue: _username,
                            autofillHints: const [AutofillHints.username, AutofillHints.email],
                            keyboardType: TextInputType.emailAddress,
                            decoration: InputDecoration(hintText: 'email'),
                            onChanged: (v) => setState(() => _username = v),
                            validator: (v) => (v ?? "").isEmpty ? "email cannot be empty" : null,
                          ),
                          TextFormField(
                            initialValue: _password,
                            obscureText: _isObscured,
                            autofillHints: const [AutofillHints.password],
                            decoration: InputDecoration(
                              hintText: 'password',
                              suffixIcon: obscureicon,
                            ),
                            onChanged: (v) => setState(() => _password = v),
                            validator: (v) => (v ?? "").isEmpty ? "password cannot be empty" : null,
                          ),
                          Visibility(
                            visible: widget.confirmation,
                            maintainAnimation: true,
                            maintainSize: false,
                            maintainState: true,
                            child: TextFormField(
                              obscureText: _isObscured,
                              autofillHints: const [AutofillHints.password],
                              decoration: InputDecoration(
                                hintText: 'confirm password',
                                suffixIcon: obscureicon,
                              ),
                              onChanged: (v) => setState(() => _confirm = v),
                              validator: (v) => v != _password ? "passwords must match" : null,
                            ),
                          ),
                        ],
                      ),
                    ),
                    Visibility(
                      visible: widget.confirmation,
                      maintainAnimation: true,
                      maintainSize: false,
                      maintainState: true,
                      child: forms.Checkbox(
                        Text.rich(
                          TextSpan(
                            text: 'By continuing you accept the ',
                            children: [
                              ds.Hyperlink.inline(
                                'terms of service',
                                url: 'https://retrovibe.space/terms',
                              ),
                            ],
                          ),
                        ),
                        value: _acceptedTos,
                        onChanged: (v) => setState(() => _acceptedTos = v ?? false),
                      ),
                    ),
                    ds.LoadingButton(
                      const Text('Login'),
                      onPressed: _seed,
                      disabled:
                          loading ||
                          _username.isEmpty ||
                          _password.isEmpty ||
                          (widget.confirmation && (_password != _confirm || !_acceptedTos)),
                    ),
                  ],
                ),
              ),
            ),
          ),
          ds.Hint.multiline([
            Text(
              'Retrovibed takes personal privacy seriously. The information you enter here is used to seed cryptographic primatives and never leaves your device.',
            ),
          ]),
        ),
      ),
    );
  }
}
