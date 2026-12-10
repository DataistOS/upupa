// upupa_dart/test/client_test.dart
import 'dart:async';
import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:test/test.dart';
import 'package:upupa_dart/src/auth_store.dart';
import 'package:upupa_dart/src/client.dart';

class _FakeHttpClient extends http.BaseClient {
  http.BaseRequest? lastRequest;
  String? lastBody;
  int closeCount = 0;

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    lastRequest = request;
    if (request is http.Request) {
      lastBody = request.body;
    }
    return http.StreamedResponse(
      Stream.value(utf8.encode(jsonEncode({'ok': true}))),
      200,
      headers: {'content-type': 'application/json'},
    );
  }

  @override
  void close() {
    closeCount++;
    super.close();
  }
}

void main() {
  group('UpupaClient', () {
    late _FakeHttpClient fakeHttp;
    late AuthStore authStore;
    late UpupaClient client;

    setUp(() {
      fakeHttp = _FakeHttpClient();
      authStore = AuthStore();
      client = UpupaClient(
        'http://localhost:8090',
        authStore: authStore,
        httpClient: fakeHttp,
      );
    });

    tearDown(() {
      client.dispose();
    });

    test(
      'buildHeaders sets Content-Type and omits Authorization when unauthenticated',
      () {
        final headers = client.buildHeaders(customHeaders: {'X-Custom': '1'});

        expect(headers['Content-Type'], 'application/json');
        expect(headers['X-Custom'], '1');
        expect(headers.containsKey('Authorization'), isFalse);
      },
    );

    test('buildHeaders includes Bearer token when authStore is valid', () {
      authStore.save('secret_jwt');

      final headers = client.buildHeaders();

      expect(headers['Authorization'], 'Bearer secret_jwt');
    });

    test('sendGet sends GET request to baseUrl + path with headers', () async {
      authStore.save('tok_get');

      final res = await client.sendGet(
        '/api/items',
        headers: {'X-Test': 'yes'},
      );

      expect(res.statusCode, 200);
      expect(fakeHttp.lastRequest?.method, 'GET');
      expect(
        fakeHttp.lastRequest?.url.toString(),
        'http://localhost:8090/api/items',
      );
      expect(fakeHttp.lastRequest?.headers['Authorization'], 'Bearer tok_get');
      expect(fakeHttp.lastRequest?.headers['X-Test'], 'yes');
    });

    test('sendPost encodes body as JSON and sends POST request', () async {
      final res = await client.sendPost(
        '/api/items',
        body: {'name': 'widget', 'count': 3},
      );

      expect(res.statusCode, 200);
      expect(fakeHttp.lastRequest?.method, 'POST');
      expect(fakeHttp.lastBody, jsonEncode({'name': 'widget', 'count': 3}));
    });

    test('sendPatch encodes body as JSON and sends PATCH request', () async {
      final res = await client.sendPatch(
        '/api/items/1',
        body: {'name': 'updated'},
      );

      expect(res.statusCode, 200);
      expect(fakeHttp.lastRequest?.method, 'PATCH');
      expect(fakeHttp.lastBody, jsonEncode({'name': 'updated'}));
    });

    test('sendDelete sends DELETE request', () async {
      final res = await client.sendDelete('/api/items/1');

      expect(res.statusCode, 200);
      expect(fakeHttp.lastRequest?.method, 'DELETE');
      expect(
        fakeHttp.lastRequest?.url.toString(),
        'http://localhost:8090/api/items/1',
      );
    });

    test(
      'sendStreamed forwards custom BaseRequest and dispose closes client',
      () async {
        final req = http.Request(
          'POST',
          Uri.parse('http://localhost:8090/stream'),
        )..body = 'raw-stream';

        final streamedRes = await client.sendStreamed(req);
        final bodyText = await streamedRes.stream.bytesToString();

        expect(streamedRes.statusCode, 200);
        expect(bodyText, jsonEncode({'ok': true}));

        client.dispose();
        expect(fakeHttp.closeCount, 1);
      },
    );
  });
}
