// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    // 知识库文档信息（I-0133 K10）
    public class OpenApiKbDocumentInfo : TeaModel {
        // 文档ID（K07 状态查询/K08 删除的入参）
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("doc_id")]
        [Validation(Required=true)]
        public string DocId { get; set; }

        // 文件名
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("file_name")]
        [Validation(Required=true)]
        public string FileName { get; set; }

        // 文件类型（TXT/MD/JSON/CSV/XLSX/XLS/DOCX/DOC/PDF）
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("file_type")]
        [Validation(Required=false)]
        public string FileType { get; set; }

        // 文件大小（字节）
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("file_size")]
        [Validation(Required=false)]
        public string FileSize { get; set; }

        // 解析状态：PENDING/PROCESSING/COMPLETED/FAILED
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("status")]
        [Validation(Required=true)]
        public string Status { get; set; }

        // 解析失败原因（脱敏；仅 FAILED 时有值）
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("error_message")]
        [Validation(Required=false)]
        public string ErrorMessage { get; set; }

        // 解析任务ID（可能尚未分配）
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("parse_task_id")]
        [Validation(Required=false)]
        public string ParseTaskId { get; set; }

        // 创建时间（ISO 8601 带时区）
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("created_at")]
        [Validation(Required=true)]
        public string CreatedAt { get; set; }

    }

}
