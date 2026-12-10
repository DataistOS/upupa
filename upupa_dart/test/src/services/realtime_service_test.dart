// upupa_dart/test/src/services/realtime_service_test.dart
import 'dart:async';
import 'dart:convert';
import 'package:http/http.dart' as http;
import 'package:test/test.dart';
import 'package:upupa_dart/upupa_dart.dart';

class _FakeSseHttpClient extends http.BaseClient {
  final Stream<List<int>> stream;
  final int statusCode;
  http.BaseRequest? lastRequest;

  _FakeSseHttpClient({required this.stream, this.statusCode = 200});

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    lastRequest = request;
    return http.StreamedResponse(
      stream,
      statusCode,
      headers: {'content-type': 'text/event-stream'},
      request: request,
    );
  }
}

void main() {
  group('RealtimeService', () {
    test('subscribe parses SSE event and JSON data frames', () async {
      final lines = [
        'event: create\n',
        'data: {"id":"rec_1","title":"Hello"}\n',
        '\n',
        'event: update\n',
        'data: {"id":"rec_1","title":"Updated"}\n',
        '\n',
      ];

      final fakeClient = _FakeSseHttpClient(
        stream: Stream.fromIterable(lines.map(utf8.encode)),
      );

      final client = UpupaClient(
        'http://127.0.0.1:8090/',
        httpClient: fakeClient,
      );

      final events = await client.realtime.subscribe(topic: 'posts').toList();

      expect(fakeClient.lastRequest, isNotNull);
      expect(fakeClient.lastRequest!.method, 'GET');
      expect(fakeClient.lastRequest!.url.path, '/api/v1/realtime');
      expect(fakeClient.lastRequest!.url.queryParameters['topic'], 'posts');
      expect(fakeClient.lastRequest!.headers['Accept'], 'text/event-stream');

      expect(events.length, 2);
      expect(events[0].event, 'create');
      expect(events[0].data['id'], 'rec_1');
      expect(events[0].data['title'], 'Hello');

      expect(events[1].event, 'update');
      expect(events[1].data['title'], 'Updated');

      client.dispose();
    });

    test('subscribe throws UpupaServerException on 500 response', () async {
      final fakeClient = _FakeSseHttpClient(
        stream: Stream.value(utf8.encode('internal stream error')),
        statusCode: 500,
      );

      final client = UpupaClient(
        'http://127.0.0.1:8090',
        httpClient: fakeClient,
      );

      expect(
        () async => await client.realtime.subscribe().toList(),
        throwsA(isA<UpupaServerException>()),
      );

      client.dispose();
    });
  });
}
