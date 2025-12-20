# Google Ads Campaign Processor

## Purpose
Parse a comprehensive Google Ads campaign strategy document (Markdown format) and generate individual campaign files organized for easy Google Ads implementation.

## When to Use
- User provides a Google Ads campaign strategy MD file
- User asks to "process", "organize", or "split" a Google Ads campaign document
- User wants campaign data organized by region/language

## Input Requirements
- **Format**: Markdown (.md) file
- **Required sections**: Keywords, Headlines, Descriptions, Budget, Campaign Structure
- **Campaign types supported**: Search, Performance Max (asset-based structure)

## Output Structure
```
/ai docs/business/{product-name}-google-ads/
├── _MASTER-OVERVIEW.md          # Summary of all campaigns
├── LATAM-Spanish/
│   └── campaign.md
├── LATAM-Portuguese/
│   └── campaign.md
├── MENA-English/
│   └── campaign.md
├── APAC-English/
│   └── campaign.md
└── _BULK-IMPORT/
    ├── all-keywords.txt         # Ready for Google Keyword Planner
    └── negative-keywords.txt    # Ready for bulk import
```

## Processing Rules

### 1. Campaign Identification
Identify campaigns by patterns:
- `### Campaign N:` headers
- Region + Language combinations (e.g., "LATAM - Spanish", "MENA - English")
- Geographic targeting in parentheses

### 2. Extract Per Campaign
For each campaign, extract and organize:

**METADATA**
- Campaign name
- Language
- Target locations (countries/cities)
- Monthly budget allocation
- Bidding strategy recommendations

**KEYWORDS**
- High Priority (Exact/Phrase match, commercial intent)
- Medium Priority (Phrase match, mixed intent)
- Low Priority (Long-tail, informational)
- Format: `| Keyword | Match Type | Intent | Est. CPC |`

**AD COPY**
- Headlines (max 30 chars each, 15 per campaign)
- Descriptions (max 90 chars each, 6 per campaign)
- Extract character count validation

**NEGATIVE KEYWORDS**
- Global negatives (apply to all campaigns)
- Campaign-specific negatives

**AD GROUPS**
- Recommended structure from source
- Keyword groupings

**PERFORMANCE TARGETS**
- Target CPA
- Expected trials/conversions
- Target CTR
- Quality Score goals

### 3. Output Format Per Campaign File

```markdown
# {CAMPAIGN_NAME} - Google Ads Campaign

## Quick Reference
| Field | Value |
|-------|-------|
| Language | {language} |
| Locations | {countries} |
| Monthly Budget | ${amount} |
| Target CPA | ${range} |
| Bidding Strategy | {strategy} |

---

## KEYWORDS

### High Priority (Exact/Phrase Match)
| Keyword | Match Type | Est. CPC |
|---------|-----------|----------|
{extracted_keywords}

### Medium Priority
{...}

### Low Priority (Long-tail)
{...}

### Copy-Paste for Google Ads Editor
```
{keyword_list_plain_text}
```

---

## NEGATIVE KEYWORDS

### Campaign-Specific
```
{negatives}
```

### Include Global Negatives
See: `../_BULK-IMPORT/negative-keywords.txt`

---

## AD COPY

### Headlines (30 char max)
| # | Headline | Chars | Focus |
|---|----------|-------|-------|
{headlines}

### Descriptions (90 char max)
| # | Description | Chars | Focus |
|---|-------------|-------|-------|
{descriptions}

---

## AD GROUPS STRUCTURE
```
Campaign: {name}
├── {ad_group_1} - {keywords_focus}
├── {ad_group_2} - {keywords_focus}
└── ...
```

---

## PERFORMANCE TARGETS
| Metric | Target |
|--------|--------|
| Monthly Budget | ${amount} |
| Target CPA | ${range} |
| Expected Conversions | {range}/mo |
| Target CTR | {range}% |
| Quality Score Goal | {number}+ |

---

## LANDING PAGE
- URL: {recommended_url}
- Key elements: {list}
```

### 4. Master Overview Format

The `_MASTER-OVERVIEW.md` should contain:
- Total budget across all campaigns
- Campaign-by-campaign summary table
- Implementation checklist from source
- A/B testing priorities
- ROI projections

### 5. Bulk Import Files

**all-keywords.txt**: Plain text, one keyword per line, all campaigns combined
**negative-keywords.txt**: Plain text with `-` prefix, ready for Google Ads import

## Validation Checks
- [ ] Headlines ≤ 30 characters
- [ ] Descriptions ≤ 90 characters  
- [ ] Budget allocations sum to total
- [ ] Each campaign has minimum 10 keywords
- [ ] Negative keywords don't conflict with target keywords

## Error Handling
- If section missing: Note in output with `[MISSING: section_name]`
- If character limit exceeded: Flag with `⚠️ OVER LIMIT`
- If budget doesn't sum: Show discrepancy

## Example Usage

**User**: "Process this Google Ads campaign file for bzzip"
**Claude**: 
1. Read the source file
2. Identify all campaigns (expect 4: LATAM-ES, LATAM-PT, MENA-EN, APAC-EN)
3. Create output directory: `/ai docs/business/bzzip-google-ads/`
4. Generate individual campaign files
5. Generate master overview
6. Generate bulk import files
7. Report summary to user
