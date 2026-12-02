// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class SignKyaManageddidResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 实际使用的密钥 ID，格式为 <did>#keys-1
    @NameInMap("key_id")
    public String keyId;

    // 算法类型
    @NameInMap("algorithm")
    public String algorithm;

    // Multibase 编码的 Ed25519 签名
    @NameInMap("signature_multibase")
    public String signatureMultibase;

    public static SignKyaManageddidResponse build(java.util.Map<String, ?> map) throws Exception {
        SignKyaManageddidResponse self = new SignKyaManageddidResponse();
        return TeaModel.build(map, self);
    }

    public SignKyaManageddidResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public SignKyaManageddidResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public SignKyaManageddidResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public SignKyaManageddidResponse setKeyId(String keyId) {
        this.keyId = keyId;
        return this;
    }
    public String getKeyId() {
        return this.keyId;
    }

    public SignKyaManageddidResponse setAlgorithm(String algorithm) {
        this.algorithm = algorithm;
        return this;
    }
    public String getAlgorithm() {
        return this.algorithm;
    }

    public SignKyaManageddidResponse setSignatureMultibase(String signatureMultibase) {
        this.signatureMultibase = signatureMultibase;
        return this;
    }
    public String getSignatureMultibase() {
        return this.signatureMultibase;
    }

}
