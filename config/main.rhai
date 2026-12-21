fn supergraph_service(service) {
    service.map_request(|request| {
        if request.headers.contains("x-encrypted-session-key") {
            request.context["x-encrypted-session-key"] = request.headers["x-encrypted-session-key"];
        }
        if request.headers.contains("app-code") {
            request.context["app-code"] = request.headers["app-code"];
        }
        if request.headers.contains("authorization") {
            request.context["authorization"] = request.headers["authorization"];
        }
    });

    service.map_response(|response| {
        let headers = #{};

        if response.context["x-encrypted-session-key"] != () {
            headers["x-encrypted-session-key"] = [response.context["x-encrypted-session-key"]];
        }
        if response.context["app-code"] != () {
            headers["app-code"] = [response.context["app-code"]];
        }
        if response.context["authorization"] != () {
            headers["authorization"] = [response.context["authorization"]];
        }

        let coproc_req = #{
            "version": 1,
            "stage": "RouterResponse",
            "headers": headers,
            "body": response.body
        };

        try {
            let coproc_res = Http::post("http://127.0.0.1:8081/", #{
                "body": coproc_req,
                "headers": #{ "Content-Type": "application/json" }
            }).wait();

            if coproc_res.status == 200 {
                let json_body = coproc_res.json();
                if json_body != () && json_body.body != () {
                    response.body = json_body.body;
                }
            }
        } catch(err) {
            print("Coprocessor bridge error: " + err);
        }
    });
}
