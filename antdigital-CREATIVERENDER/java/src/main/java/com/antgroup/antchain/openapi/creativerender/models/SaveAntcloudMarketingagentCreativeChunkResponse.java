// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class SaveAntcloudMarketingagentCreativeChunkResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // AFTS文件ID
    @NameInMap("file_id")
    public String fileId;

    // 最终OSS文件路径
    @NameInMap("oss_file_path")
    public String ossFilePath;

    // 文件访问地址
    @NameInMap("access_url")
    public String accessUrl;

    public static SaveAntcloudMarketingagentCreativeChunkResponse build(java.util.Map<String, ?> map) throws Exception {
        SaveAntcloudMarketingagentCreativeChunkResponse self = new SaveAntcloudMarketingagentCreativeChunkResponse();
        return TeaModel.build(map, self);
    }

    public SaveAntcloudMarketingagentCreativeChunkResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public SaveAntcloudMarketingagentCreativeChunkResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public SaveAntcloudMarketingagentCreativeChunkResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public SaveAntcloudMarketingagentCreativeChunkResponse setFileId(String fileId) {
        this.fileId = fileId;
        return this;
    }
    public String getFileId() {
        return this.fileId;
    }

    public SaveAntcloudMarketingagentCreativeChunkResponse setOssFilePath(String ossFilePath) {
        this.ossFilePath = ossFilePath;
        return this;
    }
    public String getOssFilePath() {
        return this.ossFilePath;
    }

    public SaveAntcloudMarketingagentCreativeChunkResponse setAccessUrl(String accessUrl) {
        this.accessUrl = accessUrl;
        return this;
    }
    public String getAccessUrl() {
        return this.accessUrl;
    }

}
